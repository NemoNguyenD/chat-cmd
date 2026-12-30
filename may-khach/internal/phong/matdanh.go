package phong

import (
	"crypto/rand"
	"math/big"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	loaiVat = strings.Fields("Cáo Sói Hổ Báo Gấu Rồng Phượng Ưng Cú Quạ Hạc Sếu Nhím Sóc Thỏ Nai Hươu Voi Ngựa Trâu Rùa Mèo Chồn Rái_cá Hải_cẩu Cá_heo Cá_voi Cá_mập Bạch_tuộc Tê_giác Kỳ_lân Đại_bàng Bồ_câu Chim_sẻ Vẹt Công Kiến Ong Dế Bọ_cạp")
	tinhTu  = strings.Fields("Bạc Vàng Đỏ Xanh Tím Trắng Đen Xám Nâu Hồng Lửa Băng Gió Mây Sấm Bão Sương Tuyết Trăng Sao Đêm Lặng Nhanh Tinh_ranh Vui Lười Ngầu Bí_ẩn Tàng_hình Gan_dạ Thầm_lặng Lang_thang")
)

const toiDaMatDanh = 24 // ký tự

func chon(ds []string) string {
	n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(ds))))
	return strings.ReplaceAll(ds[n.Int64()], "_", " ")
}

// MatDanhMoi sinh mật danh ngẫu nhiên, ví dụ "Cáo Bạc".
func MatDanhMoi() string { return chon(loaiVat) + " " + chon(tinhTu) }

// LocMatDanh chỉ giữ chữ, số, dấu cách và - _ . ; rỗng nghĩa là không dùng được.
func LocMatDanh(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsLetter(r), unicode.IsMark(r), unicode.IsDigit(r), r == '-', r == '_', r == '.':
			return r
		case unicode.IsSpace(r):
			return ' '
		}
		return -1
	}, strings.ToValidUTF8(s, ""))
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > toiDaMatDanh {
		s = strings.TrimSpace(string([]rune(s)[:toiDaMatDanh]))
	}
	if strings.IndexFunc(s, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) < 0 {
		return ""
	}
	return s
}

// LocChu bỏ mọi ký tự điều khiển để người gửi không phá được màn hình người nhận.
func LocChu(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		switch {
		case r == '\n', r == '\r', r == '\t', r == 0x2028, r == 0x2029:
			return ' '
		case unicode.IsControl(r):
			return -1
		case r == 0x200d: // nối emoji
			return r
		case unicode.Is(unicode.Cf, r): // đảo chiều chữ, ký tự tàng hình...
			return -1
		}
		return r
	}, strings.ToValidUTF8(s, "\uFFFD")))
}
