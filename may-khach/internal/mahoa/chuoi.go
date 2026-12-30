package mahoa

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
)

const (
	dauTin = 12 // đời khóa(4) + số thứ tự(8)
	// ToiDaTin: 15 khối 256 byte trừ 2 byte độ dài; cộng phần đầu vẫn dưới 4096 byte server cho phép.
	ToiDaTin   = 15*khoi - 2
	toiDaNhay  = 2000
	daiKhoaTin = 4 + 8 + 32
)

var (
	ErrQuaDai   = errors.New("tin quá dài")
	ErrTinCu    = errors.New("tin bị phát lại")
	ErrKhacKhoa = errors.New("tin dùng khóa chưa được nhận")
)

// Chuoi: mỗi người có một chuỗi khóa để gửi cả phòng. Mỗi tin dùng một khóa riêng rồi bỏ,
// chuỗi chỉ đi tới: có khóa hiện tại không tính ngược ra khóa của tin cũ.
type Chuoi struct {
	doi uint32
	so  uint64 // số thứ tự của tin kế tiếp, không quay lại khi đổi khóa
	ck  [32]byte
}

func ChuoiMoi() *Chuoi {
	c := &Chuoi{doi: 1, so: 1}
	rand.Read(c.ck[:])
	return c
}

// DoiKhoa: dùng khi có người rời phòng.
func (c *Chuoi) DoiKhoa() {
	c.doi++
	rand.Read(c.ck[:])
}

// Xuat để gửi qua kênh riêng cho người khác trong phòng.
func (c *Chuoi) Xuat() []byte {
	b := make([]byte, 0, daiKhoaTin)
	b = binary.BigEndian.AppendUint32(b, c.doi)
	b = binary.BigEndian.AppendUint64(b, c.so)
	return append(b, c.ck[:]...)
}

// NhanChuoi đọc khóa người khác đưa. cu là chuỗi đang có của người đó (nil nếu lần đầu).
// thieu là số tin server đã làm mất giữa hai đời khóa.
func NhanChuoi(b []byte, cu *Chuoi) (c *Chuoi, thieu uint64, con []byte, err error) {
	if len(b) < daiKhoaTin {
		return nil, 0, nil, ErrGiaiMa
	}
	c = &Chuoi{doi: binary.BigEndian.Uint32(b), so: binary.BigEndian.Uint64(b[4:])}
	copy(c.ck[:], b[12:])
	if cu != nil {
		if c.doi <= cu.doi || c.so < cu.so {
			return nil, 0, nil, ErrTinCu
		}
		thieu = c.so - cu.so
	}
	return c, thieu, b[daiKhoaTin:], nil
}

func (c *Chuoi) buoc() []byte {
	h := hmac.New(sha256.New, c.ck[:])
	h.Write([]byte{1})
	khoaTin := h.Sum(nil)
	h.Reset()
	h.Write([]byte{2})
	copy(c.ck[:], h.Sum(nil))
	c.so++
	return khoaTin
}

func (p *KhoaPhong) nhanKem(ai ID, dau []byte) []byte {
	b := append([]byte(nhan+"tin "), p.SoHieu[:]...)
	return append(append(b, ai[:]...), dau...)
}

// MaHoaTin mã hóa một tin gửi cả phòng.
func (p *KhoaPhong) MaHoaTin(c *Chuoi, toi ID, d []byte) ([]byte, error) {
	if len(d) > ToiDaTin {
		return nil, ErrQuaDai
	}
	dau := binary.BigEndian.AppendUint32(make([]byte, 0, dauTin), c.doi)
	dau = binary.BigEndian.AppendUint64(dau, c.so)
	kem := p.nhanKem(toi, dau)
	// Khóa chỉ dùng cho đúng một tin nên số đếm luôn là 0
	return gcm(c.buoc()).Seal(dau, soDem(0), dem(d), kem), nil
}

// GiaiMaTin giải mã; thieu là số tin bị mất ngay trước tin này. Lỗi thì chuỗi giữ nguyên.
func (p *KhoaPhong) GiaiMaTin(c *Chuoi, tu ID, m []byte) (d []byte, thieu uint64, err error) {
	if len(m) < dauTin {
		return nil, 0, ErrGiaiMa
	}
	doi, so := binary.BigEndian.Uint32(m), binary.BigEndian.Uint64(m[4:])
	switch {
	case doi < c.doi || (doi == c.doi && so < c.so):
		return nil, 0, ErrTinCu
	case doi > c.doi:
		return nil, 0, ErrKhacKhoa
	case so-c.so > toiDaNhay:
		return nil, 0, ErrGiaiMa
	}
	thu := *c
	thieu = so - c.so
	for thu.so < so {
		thu.buoc()
	}
	d, err = gcm(thu.buoc()).Open(nil, soDem(0), m[dauTin:], p.nhanKem(tu, m[:dauTin]))
	if err != nil {
		return nil, 0, ErrGiaiMa
	}
	if d, err = boDem(d); err != nil {
		return nil, 0, err
	}
	*c = thu
	return d, thieu, nil
}
