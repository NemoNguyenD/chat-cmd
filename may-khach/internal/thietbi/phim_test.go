package thietbi

import (
	"math/rand"
	"reflect"
	"testing"
)

func chu(s string) (ra []SuKien) {
	for _, r := range s {
		ra = append(ra, SuKien{Phim: KyTu, Chu: r})
	}
	return
}

func TestDocByte(t *testing.T) {
	vao := "tiếng\x7f\x1b[A\x1bOB\x1b[5~\x1b[3~\x1b[200~a\nb\x1b[201~\r\x03\x1b[<0;1;1M🦊"
	can := append(chu("tiếng"), SuKien{Phim: XoaLui}, SuKien{Phim: Len}, SuKien{Phim: Xuong}, SuKien{Phim: TrangLen}, SuKien{Phim: Xoa})
	can = append(append(can, chu("a b")...), SuKien{Phim: Enter}, SuKien{Phim: Ngat})
	can = append(can, chu("🦊")...)
	r := rand.New(rand.NewSource(1))
	for range 3000 { // cắt vụn ở mọi vị trí vẫn phải đọc ra như nhau
		var d boDoc
		var ra []SuKien
		for b := []byte(vao); len(b) > 0; {
			n := 1 + r.Intn(len(b))
			ra = append(ra, d.doc(b[:n])...)
			b = b[n:]
		}
		if !reflect.DeepEqual(ra, can) {
			t.Fatalf("\n%v\n%v", ra, can)
		}
	}
}
