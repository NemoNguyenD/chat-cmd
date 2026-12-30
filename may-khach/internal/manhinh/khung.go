package manhinh

import (
	"fmt"
	"strings"
)

// Khung vẽ cả màn hình nhưng chỉ gửi những dòng thay đổi, để không nháy.
type Khung struct {
	cu    []string
	c, h  int
	troCu [2]int
	daMo  bool
}

const (
	MoManHinh   = "\x1b[?1049h\x1b[?2004h\x1b[2J" // màn hình riêng: thoát ra là cửa sổ trở lại như cũ, không để lại tin
	DongManHinh = "\x1b[?2004l\x1b[0m\x1b[2J\x1b[?1049l\x1b[?25h"
)

// VeLai buộc vẽ lại toàn bộ ở lần sau.
func (k *Khung) VeLai() { k.cu = nil }

// Ve trả chuỗi cần in. dong đã có màu; hang, cot là vị trí con trỏ (tính từ 0).
func (k *Khung) Ve(c, h int, dong []string, hang, cot int) string {
	var b strings.Builder
	if k.c != c || k.h != h || k.cu == nil {
		k.c, k.h, k.cu = c, h, nil
	}
	doi := false
	for i, d := range dong {
		if k.cu != nil && i < len(k.cu) && k.cu[i] == d {
			continue
		}
		if !doi {
			b.WriteString("\x1b[?25l")
			doi = true
		}
		fmt.Fprintf(&b, "\x1b[%d;1H\x1b[0m\x1b[K%s", i+1, d)
	}
	if !doi && k.troCu == [2]int{hang, cot} {
		return ""
	}
	k.cu, k.troCu = append([]string(nil), dong...), [2]int{hang, cot}
	fmt.Fprintf(&b, "\x1b[0m\x1b[%d;%dH\x1b[?25h", hang+1, cot+1)
	return b.String()
}

// Dong trả các dòng đang hiện.
func (k *Khung) Dong() []string { return k.cu }
