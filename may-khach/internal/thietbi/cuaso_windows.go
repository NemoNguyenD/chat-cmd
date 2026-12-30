package thietbi

import (
	"errors"
	"os"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var (
	k32              = syscall.NewLazyDLL("kernel32.dll")
	setConsoleMode   = k32.NewProc("SetConsoleMode")
	readConsoleInput = k32.NewProc("ReadConsoleInputW")
	screenBufferInfo = k32.NewProc("GetConsoleScreenBufferInfo")
)

const (
	vaoXuLy, vaoDong, vaoHien, vaoCuaSo, vaoChuot, vaoVT = 0x1, 0x2, 0x4, 0x8, 0x10, 0x200
	raXuLy, raVT                                         = 0x1, 0x4
	skPhim, skCuaSo                                      = 1, 4
)

type CuaSo struct {
	vao, ra     syscall.Handle
	cuVao, cuRa uint32
}

func datMode(h syscall.Handle, m uint32) error {
	if r, _, e := setConsoleMode.Call(uintptr(h), uintptr(m)); r == 0 {
		return e
	}
	return nil
}

func Mo() (*CuaSo, error) {
	c := &CuaSo{vao: syscall.Handle(os.Stdin.Fd()), ra: syscall.Handle(os.Stdout.Fd())}
	if syscall.GetConsoleMode(c.vao, &c.cuVao) != nil || syscall.GetConsoleMode(c.ra, &c.cuRa) != nil {
		return nil, ErrKhongPhaiCuaSo
	}
	if datMode(c.ra, c.cuRa|raXuLy|raVT) != nil {
		return nil, errors.New("cửa sổ lệnh quá cũ, cần Windows 10 trở lên")
	}
	// Đọc từng phím; giữ nguyên các cài đặt khác của người dùng (bôi đen để chép, chuột phải để dán)
	if err := datMode(c.vao, c.cuVao&^(vaoXuLy|vaoDong|vaoHien|vaoChuot|vaoVT)|vaoCuaSo); err != nil {
		datMode(c.ra, c.cuRa)
		return nil, err
	}
	return c, nil
}

func (c *CuaSo) Dong() {
	datMode(c.vao, c.cuVao)
	datMode(c.ra, c.cuRa)
}

func (c *CuaSo) Co() (cot, hang int, err error) {
	var i struct {
		coX, coY, troX, troY   int16
		mau                    uint16
		trai, tren, phai, duoi int16
		toiDaX, toiDaY         int16
	}
	if r, _, e := screenBufferInfo.Call(uintptr(c.ra), uintptr(unsafe.Pointer(&i))); r == 0 {
		return 0, 0, e
	}
	return int(i.phai-i.trai) + 1, int(i.duoi-i.tren) + 1, nil
}

func (c *CuaSo) In(s string) { os.Stdout.WriteString(s) } // Go tự đổi sang UTF-16 khi in ra cửa sổ lệnh

// INPUT_RECORD, phần dành cho phím
type banGhi struct {
	loai     uint16
	_        uint16
	nhan     int32
	lap      uint16
	phim     uint16
	quet     uint16
	chu      uint16
	trangTai uint32
}

func (c *CuaSo) Doc(ra chan<- SuKien) {
	b := make([]banGhi, 256)
	var d boPhim
	for {
		var n uint32
		if r, _, _ := readConsoleInput.Call(uintptr(c.vao), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), uintptr(unsafe.Pointer(&n))); r == 0 {
			close(ra)
			return
		}
		for _, s := range d.doc(b[:n]) {
			ra <- s
		}
	}
}

type boPhim struct{ cao uint16 } // nửa đầu của emoji, chờ nửa sau

func (d *boPhim) doc(b []banGhi) (ra []SuKien) {
	for i, g := range b {
		if g.loai == skCuaSo {
			ra = append(ra, SuKien{Phim: DoiCo})
			continue
		}
		// Alt + số trên bàn phím số trả chữ khi NHẢ phím Alt (0x12)
		if g.loai != skPhim || (g.nhan == 0 && !(g.phim == 0x12 && g.chu != 0)) {
			continue
		}
		for range max(g.lap, 1) {
			if g.chu == 0 {
				if p, ok := phimLenh[g.phim]; ok {
					ra = append(ra, SuKien{Phim: p})
				}
				continue
			}
			r := rune(g.chu)
			switch {
			case r >= 0xd800 && r < 0xdc00:
				d.cao = g.chu
				continue
			case utf16.IsSurrogate(r):
				if r = utf16.DecodeRune(rune(d.cao), r); r == 0xfffd {
					continue
				}
			}
			d.cao = 0
			if r == 0x1b {
				ra = append(ra, SuKien{Phim: Esc})
				continue
			}
			if r < 32 || r == 0x7f {
				if (r == '\r' || r == '\n') && conChu(b[i+1:]) {
					// Đang dán nhiều dòng: thành dấu cách, không gửi từng dòng
					ra = append(ra, SuKien{Phim: KyTu, Chu: ' '})
				} else if s, ok := dieuKhien(r); ok {
					ra = append(ra, s)
				}
				continue
			}
			ra = append(ra, SuKien{Phim: KyTu, Chu: r})
		}
	}
	return
}

func conChu(b []banGhi) bool {
	for _, g := range b {
		if g.loai == skPhim && g.nhan != 0 && g.chu >= 32 {
			return true
		}
	}
	return false
}

var phimLenh = map[uint16]Phim{0x21: TrangLen, 0x22: TrangXuong, 0x23: Cuoi, 0x24: Dau, 0x25: Trai, 0x26: Len, 0x27: Phai, 0x28: Xuong, 0x2e: Xoa}
