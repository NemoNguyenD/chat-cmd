package giaodien

import (
	"context"
	"errors"
	"math/rand"
	"regexp"
	"strings"
	"testing"
	"time"

	"chat-cmd/internal/manhinh"
	"chat-cmd/internal/phong"
	"chat-cmd/internal/thietbi"
)

type cuaSoGia struct {
	c, h int
	ra   strings.Builder
}

func (c *cuaSoGia) Co() (int, int, error) { return c.c, c.h, nil }
func (c *cuaSoGia) In(s string)           { c.ra.WriteString(s) }

type phongGia struct {
	so  uint32
	gui []string
	loi error
}

func (p *phongGia) Gui(s string) (uint32, error) {
	if p.loi != nil {
		return 0, p.loi
	}
	p.so++
	p.gui = append(p.gui, s)
	return p.so, nil
}
func (p *phongGia) DatMatDanh(s string) (string, error)          { return s, nil }
func (p *phongGia) DanhSach() []string                           { return []string{"Sói Đêm"} }
func (p *phongGia) DoTre(context.Context) (time.Duration, error) { return time.Millisecond, nil }

var maMau = regexp.MustCompile("\x1b\\[[0-9;?]*[a-zA-Z]")
var viTri = regexp.MustCompile("\x1b\\[(\\d+);(\\d+)H")

func moi(c, h int) (*GiaoDien, *cuaSoGia, *phongGia) {
	cs, p := &cuaSoGia{c: c, h: h}, &phongGia{}
	return &GiaoDien{cs: cs, p: p, tt: ThongTin{MaPhong: "ban-be"}, mang: true, treMs: -1, doTre: make(chan ketQuaDo, 4)}, cs, p
}

// Thao tác ngẫu nhiên ở mọi cỡ cửa sổ: không sập, không vẽ tràn ra ngoài.
func TestNgauNhien(t *testing.T) {
	r := rand.New(rand.NewSource(3))
	kho := []rune("aệ 🦊你\u0323/x")
	chu := func() string {
		var b strings.Builder
		for range r.Intn(200) {
			b.WriteRune(kho[r.Intn(len(kho))])
		}
		return b.String()
	}
	ctx := context.Background()
	for range 300 {
		g, cs, _ := moi(1+r.Intn(100), 1+r.Intn(30))
		for range 200 {
			switch r.Intn(6) {
			case 0:
				g.xuLySuKien(ctx, phong.SuKien{Loai: phong.LoaiSuKien(r.Intn(int(phong.Dung))), Ai: "Cáo Bạc", Chu: chu(), So: r.Intn(3), MaTin: uint32(r.Intn(9)), Luc: time.Now()})
			case 1:
				cs.c, cs.h = 1+r.Intn(100), 1+r.Intn(30)
			default:
				g.xuLyPhim(ctx, thietbi.SuKien{Phim: thietbi.Phim(r.Intn(int(thietbi.DoiCo) + 1)), Chu: kho[r.Intn(len(kho))]})
			}
			cs.ra.Reset()
			g.ve()
			c, h := g.co()
			for _, m := range viTri.FindAllStringSubmatch(cs.ra.String(), -1) {
				if len(m[1]) > 2 || len(m[1]) == 2 && m[1] > "30" {
					t.Fatal("con trỏ ra ngoài", m, c, h)
				}
			}
			for _, d := range g.khung.Dong() {
				if w := manhinh.Rong(maMau.ReplaceAllString(d, "")); w > c {
					t.Fatalf("dòng rộng %d, cửa sổ %d: %q", w, c, d)
				}
			}
			if n := len(g.khung.Dong()); n != h {
				t.Fatal("vẽ", n, "dòng, cửa sổ", h)
			}
		}
	}
}

func TestQuaDaiGiuLaiChu(t *testing.T) {
	g, _, p := moi(80, 20)
	p.loi = phong.ErrQuaDai
	g.nhap.Dat("dài lắm")
	g.gui(context.Background())
	if g.nhap.Chu() != "dài lắm" {
		t.Fatal("phải giữ lại chữ để người dùng cắt bớt")
	}
	p.loi = errors.New("x")
	g.gui(context.Background())
	p.loi = nil
	g.gui(context.Background())
	if !g.nhap.Trong() || len(p.gui) != 1 {
		t.Fatal(p.gui)
	}
}

// Giao diện đứng (người dùng đang bôi đen chữ trong cmd) thì phòng vẫn không bị kẹt.
func TestBomKhongKet(t *testing.T) {
	ctx, huy := context.WithCancel(context.Background())
	defer huy()
	vao := make(chan phong.SuKien)
	ra := bom(ctx, vao)
	for i := range 5000 {
		select {
		case vao <- phong.SuKien{So: i}:
		case <-time.After(time.Second):
			t.Fatal("kẹt ở", i)
		}
	}
	for i := range 5000 {
		if s := <-ra; s.So != i {
			t.Fatal("sai thứ tự", s.So, i)
		}
	}
}
