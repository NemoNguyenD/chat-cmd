package manhinh

import (
	"math/rand"
	"strings"
	"testing"
)

const vnRoi = "Tiê\u0301ng Viê\u0323t co\u0301 dâ\u0301u: ư\u0303 ơ\u0323 a\u0306\u0301 a\u0302\u0323 a\u0323\u0302 đ"

func TestGhepDau(t *testing.T) {
	if s := GhepDau(vnRoi); s != "Tiếng Việt có dấu: ữ ợ ắ ậ ậ đ" {
		t.Fatalf("%q", s)
	}
	if s := GhepDau("x\u0323"); s != "x\u0323" {
		t.Fatalf("không ghép được thì giữ nguyên: %q", s)
	}
}

func TestNgatDong(t *testing.T) {
	if s := strings.Join(NgatDong("một hai ba bốn năm", 0, 8), "|"); s != "một hai|ba bốn|năm" {
		t.Fatal(s)
	}
	r := rand.New(rand.NewSource(1))
	kho := []rune("ab  ệữ你🦊 \u0323—x")
	for range 20000 {
		var b []rune
		for range r.Intn(60) {
			b = append(b, kho[r.Intn(len(kho))])
		}
		n, dau := 2+r.Intn(20), r.Intn(25)
		s := string(b)
		ds := NgatDong(s, dau, n)
		for i, d := range ds {
			if w := Rong(d); w > n || i == 0 && w > max(n-dau, 0) {
				t.Fatalf("dòng %d rộng %d > %d: %q", i, w, n, s)
			}
		}
		bo := func(x string) string { return strings.ReplaceAll(x, " ", "") }
		if bo(strings.Join(ds, "")) != bo(s) {
			t.Fatalf("mất chữ: %q -> %q", s, ds)
		}
	}
}

func TestONhap(t *testing.T) {
	go_ := func(o *ONhap, s string) {
		for _, r := range s {
			if r == '\b' {
				o.XoaLui()
			} else {
				o.Chen(r)
			}
		}
	}
	var o ONhap
	go_(&o, "tie\bê\bếng vie\bêt\b\bệt") // cách Unikey sửa dấu: lùi rồi gõ lại
	if s := o.Chu(); s != "tiếng việt" {
		t.Fatalf("%q", s)
	}
	o.XoaHet()
	go_(&o, "e\u0302\u0301\b\u0300") // ế tổ hợp, lùi 1 bỏ đúng dấu sắc, thêm huyền
	if s := o.Chu(); s != "ề" {
		t.Fatalf("%q", s)
	}
	o.Dat("a🦊ệ")
	for _, can := range []int{5 - 1, 3 - 0, 1, 0} {
		_, _, cot := o.Dong(50)
		if cot != can {
			t.Fatal("con trỏ sai", cot, can)
		}
		o.Trai()
	}
	r := rand.New(rand.NewSource(2))
	for range 20000 {
		o.XoaHet()
		for range r.Intn(40) {
			switch r.Intn(10) {
			case 0:
				o.XoaLui()
			case 1:
				o.Xoa()
			case 2:
				o.Trai()
			case 3:
				o.Phai()
			case 4:
				o.Dau()
			case 5:
				o.XoaTu()
			default:
				o.Chen([]rune("aê\u0323🦊 你")[r.Intn(6)])
			}
		}
		n := 2 + r.Intn(20)
		ds, h, c := o.Dong(n)
		if h < 0 || h >= len(ds) || c < 0 || c > n || strings.Join(ds, "") != o.Chu() {
			t.Fatal(ds, h, c, n)
		}
		for _, d := range ds {
			if Rong(d) > n {
				t.Fatal("tràn", d)
			}
		}
	}
}
