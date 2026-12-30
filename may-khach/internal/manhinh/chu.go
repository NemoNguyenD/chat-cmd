// Package manhinh: tính độ rộng chữ, ngắt dòng, ô nhập và vẽ màn hình. Không phụ thuộc hệ điều hành.
package manhinh

import (
	"strings"
	"unicode"
)

// GhepDau ghép dấu rời (bộ gõ kiểu "Unicode tổ hợp", tên file trên Mac...) thành chữ có dấu để hiện đúng.
func GhepDau(s string) string {
	coDau := false
	for _, r := range s {
		if r >= 0x300 && r <= 0x36f {
			coDau = true
			break
		}
	}
	if !coDau {
		return s
	}
	ra := make([]rune, 0, len(s))
	for _, r := range s {
		if n := len(ra); n > 0 {
			if g, ok := bangGhep[[2]rune{ra[n-1], r}]; ok {
				ra[n-1] = g
				continue
			}
		}
		ra = append(ra, r)
	}
	return string(ra)
}

var rong2 = &unicode.RangeTable{
	R16: []unicode.Range16{{0x1100, 0x115f, 1}, {0x231a, 0x231b, 1}, {0x23e9, 0x23ec, 1}, {0x23f0, 0x23f0, 1}, {0x23f3, 0x23f3, 1},
		{0x25fd, 0x25fe, 1}, {0x2614, 0x2615, 1}, {0x2648, 0x2653, 1}, {0x267f, 0x267f, 1}, {0x2693, 0x2693, 1}, {0x26a1, 0x26a1, 1},
		{0x26aa, 0x26ab, 1}, {0x26bd, 0x26be, 1}, {0x26c4, 0x26c5, 1}, {0x26ce, 0x26ce, 1}, {0x26d4, 0x26d4, 1}, {0x26ea, 0x26ea, 1},
		{0x26f2, 0x26f3, 1}, {0x26f5, 0x26f5, 1}, {0x26fa, 0x26fa, 1}, {0x26fd, 0x26fd, 1}, {0x2705, 0x2705, 1}, {0x270a, 0x270b, 1},
		{0x2728, 0x2728, 1}, {0x274c, 0x274c, 1}, {0x274e, 0x274e, 1}, {0x2753, 0x2755, 1}, {0x2757, 0x2757, 1}, {0x2795, 0x2797, 1},
		{0x27b0, 0x27b0, 1}, {0x27bf, 0x27bf, 1}, {0x2b1b, 0x2b1c, 1}, {0x2b50, 0x2b50, 1}, {0x2b55, 0x2b55, 1},
		{0x2e80, 0x303e, 1}, {0x3041, 0xa4cf, 1}, {0xa960, 0xa97f, 1}, {0xac00, 0xd7a3, 1}, {0xf900, 0xfaff, 1}, {0xfe30, 0xfe6f, 1}, {0xff00, 0xff60, 1}, {0xffe0, 0xffe6, 1}},
	R32: []unicode.Range32{{0x16fe0, 0x18dff, 1}, {0x1b000, 0x1b2ff, 1}, {0x1f004, 0x1f004, 1}, {0x1f0cf, 0x1f0cf, 1}, {0x1f18e, 0x1f18e, 1},
		{0x1f191, 0x1f19a, 1}, {0x1f200, 0x1f320, 1}, {0x1f32d, 0x1f335, 1}, {0x1f337, 0x1f37c, 1}, {0x1f37e, 0x1f393, 1}, {0x1f3a0, 0x1f3ca, 1},
		{0x1f3cf, 0x1f3d3, 1}, {0x1f3e0, 0x1f3f0, 1}, {0x1f3f4, 0x1f3f4, 1}, {0x1f3f8, 0x1f43e, 1}, {0x1f440, 0x1f440, 1}, {0x1f442, 0x1f4fc, 1},
		{0x1f4ff, 0x1f53d, 1}, {0x1f54b, 0x1f567, 1}, {0x1f57a, 0x1f57a, 1}, {0x1f595, 0x1f596, 1}, {0x1f5a4, 0x1f5a4, 1}, {0x1f5fb, 0x1f64f, 1},
		{0x1f680, 0x1f6c5, 1}, {0x1f6cc, 0x1f6cc, 1}, {0x1f6d0, 0x1f6d7, 1}, {0x1f6dc, 0x1f6df, 1}, {0x1f6eb, 0x1f6ec, 1}, {0x1f6f4, 0x1f6fc, 1},
		{0x1f7e0, 0x1f7f0, 1}, {0x1f90c, 0x1f9ff, 1}, {0x1fa70, 0x1faff, 1}, {0x20000, 0x3fffd, 1}},
}

// RongKyTu số ô một ký tự chiếm trên màn hình.
func RongKyTu(r rune) int {
	switch {
	case r < 32 || r == 0x7f:
		return 0
	case r < 0x300:
		return 1
	case r == 0x200d, r >= 0xfe00 && r <= 0xfe0f, unicode.In(r, unicode.Mn, unicode.Me):
		return 0
	case unicode.Is(rong2, r):
		return 2
	}
	return 1
}

func Rong(s string) (n int) {
	for _, r := range s {
		n += RongKyTu(r)
	}
	return
}

// Cat giữ phần đầu vừa n ô.
func Cat(s string, n int) string {
	for i, r := range s {
		if n -= RongKyTu(r); n < 0 {
			return s[:i]
		}
	}
	return s
}

// NgatDong chia chữ thành các dòng rộng tối đa n ô, ưu tiên ngắt ở dấu cách. dau là số ô đã mất ở dòng đầu.
func NgatDong(s string, dau, n int) []string {
	n = max(n, 2)
	var ra []string
	con := max(n-dau, 0)
	dong := ""
	xuong := func() { ra = append(ra, strings.TrimRight(dong, " ")); dong = ""; con = n }
	for _, tu := range strings.SplitAfter(s, " ") {
		if w := Rong(strings.TrimRight(tu, " ")); w > con && w <= n && (dong != "" || dau > 0 && len(ra) == 0) {
			xuong()
		}
		for _, r := range tu {
			w := RongKyTu(r)
			if w > con {
				if r == ' ' {
					continue
				}
				xuong()
			}
			dong += string(r)
			con -= w
		}
	}
	return append(ra, strings.TrimRight(dong, " "))
}
