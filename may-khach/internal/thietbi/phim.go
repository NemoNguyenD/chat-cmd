// Package thietbi: bàn phím và cửa sổ lệnh trên Windows, Mac (và Linux).
package thietbi

import (
	"errors"
	"unicode/utf8"
)

type Phim int

const (
	KyTu Phim = iota // dùng Chu
	Enter
	XoaLui
	Xoa
	Trai
	Phai
	Len
	Xuong
	TrangLen
	TrangXuong
	Dau
	Cuoi
	XoaDong // Ctrl+U
	XoaTu   // Ctrl+W
	Ngat    // Ctrl+C, Ctrl+D
	Esc
	DoiCo // cửa sổ đổi kích thước
)

type SuKien struct {
	Phim Phim
	Chu  rune
}

var ErrKhongPhaiCuaSo = errors.New("cần chạy trực tiếp trong cửa sổ cmd, Windows Terminal hoặc Terminal của Mac")

func dieuKhien(b rune) (SuKien, bool) {
	switch b {
	case '\r', '\n':
		return SuKien{Phim: Enter}, true
	case 0x7f, 0x08:
		return SuKien{Phim: XoaLui}, true
	case 0x03, 0x04:
		return SuKien{Phim: Ngat}, true
	case 0x01:
		return SuKien{Phim: Dau}, true
	case 0x05:
		return SuKien{Phim: Cuoi}, true
	case 0x15:
		return SuKien{Phim: XoaDong}, true
	case 0x17:
		return SuKien{Phim: XoaTu}, true
	case '\t':
		return SuKien{Phim: KyTu, Chu: ' '}, true
	}
	return SuKien{}, false
}

// boDoc đọc dòng byte kiểu Unix: chữ UTF-8, phím mũi tên, dán cả đoạn. Dữ liệu cụt được giữ cho lần sau.
type boDoc struct {
	con []byte
	dan bool // đang trong đoạn dán: xuống dòng thành dấu cách, không gửi từng dòng
}

func (d *boDoc) doc(b []byte) (ra []SuKien) {
	b = append(d.con, b...)
	d.con = nil
	for len(b) > 0 {
		if b[0] == 0x1b {
			n, s, ok, thieu := d.thoat(b)
			if thieu {
				d.con = append([]byte(nil), b...)
				return
			}
			if ok {
				ra = append(ra, s)
			}
			b = b[n:]
			continue
		}
		if !utf8.FullRune(b) {
			d.con = append([]byte(nil), b...)
			return
		}
		r, n := utf8.DecodeRune(b)
		b = b[n:]
		if r == utf8.RuneError && n == 1 {
			continue
		}
		if d.dan && (r == '\r' || r == '\n' || r == '\t') {
			r = ' '
		}
		if r < 32 || r == 0x7f {
			if s, ok := dieuKhien(r); ok && !d.dan {
				ra = append(ra, s)
			}
			continue
		}
		ra = append(ra, SuKien{Phim: KyTu, Chu: r})
	}
	return
}

func (d *boDoc) thoat(b []byte) (n int, s SuKien, ok, thieu bool) {
	if len(b) == 1 {
		return 0, s, false, true
	}
	if b[1] != '[' && b[1] != 'O' {
		return 1, SuKien{Phim: Esc}, true, false
	}
	i := 2
	for i < len(b) && (b[i] < 0x40 || b[i] > 0x7e) {
		if i++; i > 32 {
			return i, s, false, false
		}
	}
	if i == len(b) {
		return 0, s, false, true
	}
	ma := string(b[2 : i+1])
	switch ma {
	case "200~":
		d.dan = true
		return i + 1, s, false, false
	case "201~":
		d.dan = false
		return i + 1, s, false, false
	}
	p, co := map[string]Phim{"A": Len, "B": Xuong, "C": Phai, "D": Trai, "H": Dau, "F": Cuoi, "1~": Dau, "7~": Dau, "4~": Cuoi, "8~": Cuoi,
		"3~": Xoa, "5~": TrangLen, "6~": TrangXuong}[ma]
	return i + 1, SuKien{Phim: p}, co, false
}
