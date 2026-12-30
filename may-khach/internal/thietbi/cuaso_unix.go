//go:build darwin || linux

package thietbi

import (
	"os"
	"os/signal"
	"syscall"
	"unsafe"
)

type CuaSo struct {
	cu  syscall.Termios
	doi chan os.Signal
}

func ioctl(fd, viec uintptr, p unsafe.Pointer) error {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, viec, uintptr(p)); e != 0 {
		return e
	}
	return nil
}

func Mo() (*CuaSo, error) {
	c := &CuaSo{doi: make(chan os.Signal, 1)}
	if ioctl(0, docCheDo, unsafe.Pointer(&c.cu)) != nil {
		return nil, ErrKhongPhaiCuaSo
	}
	if _, _, err := c.Co(); err != nil {
		return nil, ErrKhongPhaiCuaSo
	}
	m := c.cu
	m.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP | syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
	m.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	m.Cflag = m.Cflag&^(syscall.CSIZE|syscall.PARENB) | syscall.CS8
	m.Cc[syscall.VMIN], m.Cc[syscall.VTIME] = 1, 0
	if err := ioctl(0, datCheDo, unsafe.Pointer(&m)); err != nil {
		return nil, err
	}
	signal.Notify(c.doi, syscall.SIGWINCH)
	return c, nil
}

func (c *CuaSo) Dong() {
	signal.Stop(c.doi)
	ioctl(0, datCheDo, unsafe.Pointer(&c.cu))
}

// Co trả số cột, số hàng.
func (c *CuaSo) Co() (cot, hang int, err error) {
	var w struct{ hang, cot, x, y uint16 }
	err = ioctl(1, syscall.TIOCGWINSZ, unsafe.Pointer(&w))
	return int(w.cot), int(w.hang), err
}

func (c *CuaSo) In(s string) { os.Stdout.WriteString(s) }

// Doc đẩy phím vào ra cho đến khi cửa sổ đóng.
func (c *CuaSo) Doc(ra chan<- SuKien) {
	go func() {
		for range c.doi {
			ra <- SuKien{Phim: DoiCo}
		}
	}()
	var d boDoc
	b := make([]byte, 4096)
	for {
		n, err := os.Stdin.Read(b)
		if err != nil || n == 0 {
			close(ra)
			return
		}
		for _, s := range d.doc(b[:n]) {
			ra <- s
		}
	}
}
