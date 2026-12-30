package mahoa

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
)

// ID do server cấp cho mỗi kết nối.
type ID [8]byte

var (
	ErrXacThuc = errors.New("lời chào không hợp lệ")
	ErrGiaiMa  = errors.New("không giải mã được")
)

const DaiLoiChao = 64 // khóa công khai 32 + mã xác thực 32

// KhoaTam là cặp khóa X25519 cho đúng MỘT lần bắt tay với MỘT máy, chỉ nằm trong bộ nhớ.
// Không dùng lại: dùng lại có thể làm trùng khóa kênh riêng khi server phát lại lời chào.
type KhoaTam struct{ rieng *ecdh.PrivateKey }

func KhoaTamMoi() (*KhoaTam, error) {
	k, err := ecdh.X25519().GenerateKey(rand.Reader)
	return &KhoaTam{k}, err
}

func (k *KhoaTam) cong() []byte { return k.rieng.PublicKey().Bytes() }

func (p *KhoaPhong) ma(viec string, phan ...[]byte) []byte {
	h := hmac.New(sha256.New, p.xacThuc)
	h.Write([]byte(nhan + viec))
	h.Write(p.SoHieu[:])
	for _, x := range phan { // mọi phần đều có độ dài cố định nên không lẫn ranh giới
		h.Write(x)
	}
	return h.Sum(nil)
}

// Chao1: người mới vào gửi cho từng người đang có.
func (p *KhoaPhong) Chao1(k *KhoaTam, moi, cu ID) []byte {
	c := k.cong()
	return append(c, p.ma("chao 1", moi[:], cu[:], c)...)
}

// TraLoi: người đang có nhận Chao1, trả Chao2 và kênh riêng giữa hai máy.
func (p *KhoaPhong) TraLoi(k *KhoaTam, moi, cu ID, chao1 []byte) (chao2 []byte, kenh *Kenh, err error) {
	if len(chao1) != DaiLoiChao || moi == cu || !hmac.Equal(chao1[32:], p.ma("chao 1", moi[:], cu[:], chao1[:32])) {
		return nil, nil, ErrXacThuc
	}
	c := k.cong()
	chao2 = append(c, p.ma("chao 2", moi[:], cu[:], chao1[:32], c)...)
	kenh, err = p.lapKenh(k, moi, cu, chao1[:32], c, false)
	return chao2, kenh, err
}

// HoanTat: người mới nhận Chao2.
func (p *KhoaPhong) HoanTat(k *KhoaTam, moi, cu ID, chao2 []byte) (*Kenh, error) {
	c := k.cong()
	if len(chao2) != DaiLoiChao || moi == cu || !hmac.Equal(chao2[32:], p.ma("chao 2", moi[:], cu[:], c, chao2[:32])) {
		return nil, ErrXacThuc
	}
	return p.lapKenh(k, moi, cu, c, chao2[:32], true)
}

func (p *KhoaPhong) lapKenh(k *KhoaTam, moi, cu ID, congMoi, congCu []byte, laNguoiMoi bool) (*Kenh, error) {
	congKia := congMoi
	if laNguoiMoi {
		congKia = congCu
	}
	kia, err := ecdh.X25519().NewPublicKey(congKia)
	if err != nil {
		return nil, ErrXacThuc
	}
	chung, err := k.rieng.ECDH(kia) // Go từ chối điểm bậc thấp (kết quả toàn 0)
	if err != nil {
		return nil, ErrXacThuc
	}
	thongTin := nhan + "kenh rieng " + string(p.SoHieu[:]) + string(moi[:]) + string(cu[:]) + string(congMoi) + string(congCu)
	ra, err := hkdf.Key(sha256.New, chung, p.xacThuc, thongTin, 64)
	if err != nil {
		return nil, err
	}
	if laNguoiMoi {
		return &Kenh{gui: gcm(ra[:32]), nhan: gcm(ra[32:])}, nil
	}
	return &Kenh{gui: gcm(ra[32:]), nhan: gcm(ra[:32])}, nil
}

// Kenh là kênh riêng giữa đúng hai máy, dùng để đưa khóa gửi tin và mật danh.
type Kenh struct {
	gui, nhan     cipher.AEAD
	soGui, soNhan uint64
}

func (k *Kenh) MaHoa(d []byte) []byte {
	ra := k.gui.Seal(nil, soDem(k.soGui), dem(d), nil)
	k.soGui++
	return ra
}

// GiaiMa chỉ nhận đúng tin kế tiếp; tin phát lại hoặc đảo thứ tự đều bị từ chối.
func (k *Kenh) GiaiMa(m []byte) ([]byte, error) {
	d, err := k.nhan.Open(nil, soDem(k.soNhan), m, nil)
	if err != nil {
		return nil, ErrGiaiMa
	}
	k.soNhan++
	return boDem(d)
}

func gcm(khoa []byte) cipher.AEAD {
	b, err := aes.NewCipher(khoa)
	if err == nil {
		var g cipher.AEAD
		if g, err = cipher.NewGCM(b); err == nil {
			return g
		}
	}
	panic(err) // chỉ xảy ra khi độ dài khóa sai
}

func soDem(n uint64) []byte {
	b := make([]byte, 12)
	binary.BigEndian.PutUint64(b[4:], n)
	return b
}

// Đệm mọi gói thành bội số của 256 byte để độ dài không lộ nội dung.
const khoi = 256

func dem(d []byte) []byte {
	n := (len(d) + 2 + khoi - 1) / khoi * khoi
	ra := make([]byte, n)
	binary.BigEndian.PutUint16(ra, uint16(len(d)))
	copy(ra[2:], d)
	return ra
}

func boDem(d []byte) ([]byte, error) {
	if len(d) < 2 || int(binary.BigEndian.Uint16(d)) > len(d)-2 {
		return nil, ErrGiaiMa
	}
	return d[2 : 2+int(binary.BigEndian.Uint16(d))], nil
}
