package thietbi

import (
	"reflect"
	"testing"
)

func go_(ds ...any) (b []banGhi) {
	for _, x := range ds {
		var p, c uint16
		switch v := x.(type) {
		case string:
			for _, r := range v {
				b = append(b, banGhi{loai: skPhim, nhan: 1, lap: 1, phim: 0xe7, chu: uint16(r)}, banGhi{loai: skPhim, phim: 0xe7, chu: uint16(r)})
			}
			continue
		case int:
			p = uint16(v)
			c = map[uint16]uint16{0x08: 8, 0x0d: 13, 0x1b: 27}[p]
		}
		b = append(b, banGhi{loai: skPhim, nhan: 1, lap: 1, phim: p, chu: c}, banGhi{loai: skPhim, phim: p, chu: c})
	}
	return
}

func TestPhimWindows(t *testing.T) {
	var d boPhim
	kiem := func(ten string, b []banGhi, can ...SuKien) {
		t.Helper()
		if ra := d.doc(b); !reflect.DeepEqual(ra, can) {
			t.Fatalf("%s:\n%v\n%v", ten, ra, can)
		}
	}
	kiem("Unikey sửa dấu", go_("tie", 0x08, "ê", 0x08, "ế"), append(append(chu("tie"), SuKien{Phim: XoaLui}, chu("ê")[0]), SuKien{Phim: XoaLui}, chu("ế")[0])...)
	kiem("mũi tên, Enter", go_(0x26, 0x21, 0x2e, 0x0d), SuKien{Phim: Len}, SuKien{Phim: TrangLen}, SuKien{Phim: Xoa}, SuKien{Phim: Enter})
	kiem("dán hai dòng", go_("a", 0x0d, "b", 0x0d), append(chu("a b"), SuKien{Phim: Enter})...)
	kiem("emoji", []banGhi{{loai: skPhim, nhan: 1, lap: 1, chu: 0xd83e}, {loai: skPhim, chu: 0xd83e}, {loai: skPhim, nhan: 1, lap: 1, chu: 0xdd8a}}, chu("🦊")...)
	kiem("Alt+số", []banGhi{{loai: skPhim, nhan: 1, lap: 1, phim: 0x12}, {loai: skPhim, phim: 0x12, chu: 'ệ'}}, chu("ệ")...)
	kiem("giữ phím", []banGhi{{loai: skPhim, nhan: 1, lap: 3, phim: 'A', chu: 'a'}}, chu("aaa")...)
	kiem("đổi cỡ", []banGhi{{loai: skCuaSo}}, SuKien{Phim: DoiCo})
	if n := reflect.TypeOf(banGhi{}).Size(); n != 20 {
		t.Fatal("INPUT_RECORD phải dài 20 byte", n)
	}
}
