// Package mahoa: khóa và mã hóa đầu cuối. Chỉ dùng thuật toán có sẵn trong thư viện chuẩn của Go.
package mahoa

import (
	"crypto/hkdf"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"strings"
)

const (
	nhan       = "chat-cmd/v1 "
	soVong     = 600_000
	bangChu    = "0123456789abcdefghjkmnpqrstvwxyz" // 32 ký tự, bỏ i l o u cho đỡ nhầm
	daiMatKhau = 16                                 // 16 x 5 bit = 80 bit
)

var (
	ErrMatKhau = errors.New("mật khẩu phòng gồm 16 ký tự do app sinh ra, dạng xxxx-xxxx-xxxx-xxxx")
	ErrMaPhong = errors.New("mã phòng dài 3-32 ký tự, chỉ gồm chữ thường không dấu, số và dấu gạch ngang")
)

// KhoaPhong tính từ mã phòng + mật khẩu. SoHieu gửi cho server; xacThuc không bao giờ rời máy.
type KhoaPhong struct {
	SoHieu  [32]byte
	xacThuc []byte
}

// chuNgauNhien trả n ký tự của bangChu, mỗi ký tự 5 bit ngẫu nhiên.
func chuNgauNhien(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	for i := range b {
		b[i] = bangChu[b[i]&31]
	}
	return string(b)
}

// MatKhauMoi sinh mật khẩu phòng, ví dụ k7qm-2xrd-9vhp-4tnc.
func MatKhauMoi() string {
	s := chuNgauNhien(daiMatKhau)
	return s[:4] + "-" + s[4:8] + "-" + s[8:12] + "-" + s[12:]
}

// MaPhongMoi sinh mã phòng, ví dụ phong-7k2m9x.
func MaPhongMoi() string { return "phong-" + chuNgauNhien(6) }

// ChuanMatKhau bỏ gạch, khoảng trắng, chữ hoa và sửa các ký tự dễ nhầm.
func ChuanMatKhau(s string) (string, error) {
	s = strings.NewReplacer("-", "", " ", "", "\t", "", "\r", "", "\n", "", "i", "1", "l", "1", "o", "0").Replace(strings.ToLower(s))
	if len(s) != daiMatKhau || strings.Trim(s, bangChu) != "" {
		return "", ErrMatKhau
	}
	return s, nil
}

func ChuanMaPhong(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if len(s) < 3 || len(s) > 32 || strings.Trim(s, "abcdefghijklmnopqrstuvwxyz0123456789-") != "" {
		return "", ErrMaPhong
	}
	return s, nil
}

// TaoKhoaPhong mất khoảng 0,1 giây (cố ý, để việc dò mật khẩu tốn công).
func TaoKhoaPhong(maPhong, matKhau string) (*KhoaPhong, error) {
	ma, err := ChuanMaPhong(maPhong)
	if err != nil {
		return nil, err
	}
	mk, err := ChuanMatKhau(matKhau)
	if err != nil {
		return nil, err
	}
	goc, err := pbkdf2.Key(sha256.New, mk, []byte(nhan+"phong "+ma), soVong, 32)
	if err != nil {
		return nil, err
	}
	k := &KhoaPhong{xacThuc: tach(goc, "xac thuc")}
	copy(k.SoHieu[:], tach(goc, "so hieu phong"))
	return k, nil
}

func tach(goc []byte, viec string) []byte {
	ra, err := hkdf.Expand(sha256.New, goc, nhan+viec, 32)
	if err != nil {
		panic(err) // chỉ xảy ra khi độ dài sai, là hằng số ở trên
	}
	return ra
}
