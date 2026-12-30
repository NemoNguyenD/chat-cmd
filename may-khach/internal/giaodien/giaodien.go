// Package giaodien: màn hình chat trong cửa sổ lệnh.
package giaodien

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"chat-cmd/internal/manhinh"
	"chat-cmd/internal/phong"
	"chat-cmd/internal/thietbi"
)

// CuaSo là phần cửa sổ lệnh mà giao diện cần.
type CuaSo interface {
	Co() (cot, hang int, err error)
	In(string)
}

// Phong là phần của phòng chat mà giao diện cần.
type Phong interface {
	Gui(string) (uint32, error)
	DatMatDanh(string) (string, error)
	DanhSach() []string
	DoTre(context.Context) (time.Duration, error)
}

type ThongTin struct {
	MaPhong string
	MatKhau string // để hiện lại lời mời
	MoiTao  bool
}

type dong struct {
	luc      time.Time
	loai     int
	ai, chu  string
	ma       uint32
	cho      bool
	rong     int // bề rộng của bản đã ngắt dòng
	daNgat   []string
	daNgatCo bool
}

const (
	tinNguoi = iota
	tinToi
	heThong
	canhBao
)

const toiDaDong = 2000

const (
	tat  = "\x1b[0m"
	dam  = "\x1b[1m"
	mo   = "\x1b[90m"
	vang = "\x1b[33m"
	dao  = "\x1b[7m"
)

var mauTen = []string{"\x1b[96m", "\x1b[92m", "\x1b[95m", "\x1b[94m", "\x1b[93m", "\x1b[91m"}

type ketQuaDo struct {
	d    time.Duration
	err  error
	hien bool
}

type GiaoDien struct {
	cs    CuaSo
	p     Phong
	tt    ThongTin
	ten   string
	nguoi int
	mang  bool
	treMs int64
	ds    []*dong
	nhap  manhinh.ONhap
	cuon  int // số dòng đã cuộn lên
	moi   int // tin mới khi đang cuộn
	khung manhinh.Khung
	doTre chan ketQuaDo
	thoat bool
	loiRa error
}

// Chay hiện phòng chat tới khi người dùng thoát hoặc phòng dừng.
func Chay(ctx context.Context, cs CuaSo, phim <-chan thietbi.SuKien, p Phong, suKien <-chan phong.SuKien, tt ThongTin) error {
	g := &GiaoDien{cs: cs, p: p, tt: tt, mang: true, treMs: -1, doTre: make(chan ketQuaDo, 4)}
	cs.In(manhinh.MoManHinh)
	defer cs.In(manhinh.DongManHinh)
	if tt.MoiTao {
		g.loiMoi()
	}
	g.bao(heThong, "Gõ tin rồi Enter để gửi. Gõ /giup để xem các lệnh.")
	sk := bom(ctx, suKien)
	for !g.thoat {
		g.ve()
		select {
		case <-ctx.Done():
			return nil
		case s, ok := <-phim:
			if !ok {
				return nil
			}
			g.xuLyPhim(ctx, s)
			// Gom các phím đang chờ (dán cả đoạn, Unikey sửa dấu) rồi mới vẽ một lần
			for het := false; !het && !g.thoat; {
				select {
				case s, ok := <-phim:
					if !ok {
						return nil
					}
					g.xuLyPhim(ctx, s)
				default:
					het = true
				}
			}
		case s := <-sk:
			g.xuLySuKien(ctx, s)
		case s := <-g.doTre:
			if s.err == nil {
				g.treMs = s.d.Milliseconds()
			}
			switch {
			case s.hien && s.err != nil:
				g.bao(canhBao, "Chưa đo được: đang mất mạng hoặc quá chậm.")
			case s.hien:
				g.bao(heThong, fmt.Sprintf("Độ trễ tới server và về: %d ms", g.treMs))
			}
		}
	}
	return g.loiRa
}

// bom luôn đọc sự kiện ngay để phòng không bao giờ phải chờ giao diện.
func bom(ctx context.Context, vao <-chan phong.SuKien) <-chan phong.SuKien {
	ra := make(chan phong.SuKien)
	go func() {
		var hang []phong.SuKien
		for {
			var dau phong.SuKien
			var ra2 chan phong.SuKien
			if len(hang) > 0 {
				dau, ra2 = hang[0], ra
			}
			select {
			case s := <-vao:
				hang = append(hang, s)
			case ra2 <- dau:
				hang = hang[1:]
			case <-ctx.Done():
				return
			}
		}
	}()
	return ra
}

func (g *GiaoDien) them(d *dong) {
	if d.luc.IsZero() {
		d.luc = time.Now()
	}
	d.chu = manhinh.GhepDau(d.chu)
	g.ds = append(g.ds, d)
	if len(g.ds) > toiDaDong {
		g.ds = g.ds[len(g.ds)-toiDaDong:]
	}
	if g.cuon > 0 {
		c, _ := g.co()
		g.cuon += len(d.ngat(c))
		if d.loai == tinNguoi {
			g.moi++
		}
	}
}

func (g *GiaoDien) bao(loai int, chu string) { g.them(&dong{loai: loai, chu: chu}) }

func (g *GiaoDien) loiMoi() {
	g.bao(heThong, "Gửi cho bạn bè hai thứ này qua kênh riêng:")
	g.bao(heThong, "   Lệnh:      chat "+g.tt.MaPhong)
	g.bao(heThong, "   Mật khẩu:  "+g.tt.MatKhau)
}

func (g *GiaoDien) xuLySuKien(ctx context.Context, s phong.SuKien) {
	switch s.Loai {
	case phong.DaVao:
		noiLai := !g.mang
		g.mang, g.ten = true, s.Chu
		switch {
		case noiLai:
			g.bao(heThong, "Đã nối lại.")
		case s.So == 0:
			g.bao(heThong, "Mật danh của bạn là "+s.Chu+". Bạn là người đầu tiên trong phòng.")
			if !g.tt.MoiTao {
				g.bao(canhBao, "Nếu bạn bè đã vào mà bạn không thấy họ, hãy kiểm tra lại mã phòng và mật khẩu.")
			}
		default:
			g.bao(heThong, "Mật danh của bạn là "+s.Chu+". Đang có: "+strings.Join(g.p.DanhSach(), ", ")+".")
		}
		g.do(ctx, false)
	case phong.NguoiVao:
		g.bao(heThong, s.Ai+" đã vào phòng")
	case phong.NguoiRa:
		g.bao(heThong, s.Ai+" đã rời phòng")
	case phong.Tin:
		g.them(&dong{loai: tinNguoi, ai: s.Ai, chu: s.Chu, luc: s.Luc})
	case phong.DaGui:
		for i := len(g.ds) - 1; i >= 0; i-- {
			if d := g.ds[i]; d.ma == s.MaTin && d.loai == tinToi {
				d.cho, d.daNgatCo = false, false
				break
			}
		}
		if s.So == 0 {
			g.bao(canhBao, "Chưa có ai khác trong phòng nên không ai nhận được tin vừa rồi.")
		}
	case phong.DoiTen:
		g.bao(heThong, s.Chu+" đổi mật danh thành "+s.Ai)
	case phong.MatMang:
		g.mang = false
		g.bao(canhBao, "Mất kết nối, đang nối lại. Tin bạn gõ lúc này sẽ được gửi khi có mạng.")
	case phong.ThieuTin:
		g.bao(canhBao, fmt.Sprintf("Có %d tin của %s không tới được bạn.", s.So, s.Ai))
	case phong.NghiNgo:
		g.bao(canhBao, "Cảnh báo: "+s.Chu+".")
	case phong.Dung:
		g.loiRa, g.thoat = s.Loi, true
		return
	}
	g.nguoi = 1 + len(g.p.DanhSach())
}

func (g *GiaoDien) do(ctx context.Context, hien bool) {
	go func() {
		ctx, huy := context.WithTimeout(ctx, 10*time.Second)
		defer huy()
		d, err := g.p.DoTre(ctx)
		select {
		case g.doTre <- ketQuaDo{d, err, hien}:
		default:
		}
	}()
}

func (g *GiaoDien) gui(ctx context.Context) {
	s := strings.TrimSpace(g.nhap.Chu())
	g.cuon, g.moi = 0, 0
	if s == "" {
		g.nhap.XoaHet()
		return
	}
	if strings.HasPrefix(s, "/") {
		g.nhap.XoaHet()
		g.lenh(ctx, s)
		return
	}
	ma, err := g.p.Gui(s)
	switch {
	case errors.Is(err, phong.ErrQuaDai):
		// Giữ chữ lại để người dùng cắt bớt
		g.bao(canhBao, fmt.Sprintf("Tin quá dài: %d byte, tối đa %d. Hãy chia nhỏ.", len(s), phong.ToiDaChu))
	case err != nil:
		g.bao(canhBao, "Chưa gửi được: "+err.Error()+".")
	default:
		g.nhap.XoaHet()
		g.them(&dong{loai: tinToi, ai: g.ten, chu: phong.LocChu(s), ma: ma, cho: true})
	}
}

func (g *GiaoDien) lenh(ctx context.Context, s string) {
	ten, them, _ := strings.Cut(s, " ")
	them = strings.TrimSpace(them)
	switch strings.ToLower(ten) {
	case "/giup", "/help", "/?":
		for _, d := range []string{"/ai            ai đang ở trong phòng", "/ten <tên>     đổi mật danh", "/moi           hiện lại mã phòng và mật khẩu để mời thêm người",
			"/ping          đo độ trễ", "/xoa           xóa màn hình", "/thoat         rời phòng (hoặc Ctrl+C)", "Mũi tên lên/xuống, PgUp/PgDn: xem lại tin cũ"} {
			g.bao(heThong, d)
		}
	case "/ai":
		ds := g.p.DanhSach()
		g.bao(heThong, fmt.Sprintf("Trong phòng có %d người: %s", len(ds)+1, strings.Join(append([]string{g.ten + " (bạn)"}, ds...), ", ")))
	case "/ten":
		if them == "" {
			them = phong.MatDanhMoi()
		}
		t, err := g.p.DatMatDanh(manhinh.GhepDau(them))
		if err != nil {
			g.bao(canhBao, "Không đổi được: "+err.Error()+".")
			return
		}
		g.ten = t
		g.bao(heThong, "Mật danh mới của bạn là "+t)
	case "/moi":
		g.loiMoi()
	case "/ping":
		g.do(ctx, true)
	case "/xoa":
		g.ds, g.cuon, g.moi = nil, 0, 0
		g.khung.VeLai()
	case "/thoat", "/exit", "/quit":
		g.thoat = true
	default:
		g.bao(canhBao, "Không có lệnh "+phong.LocChu(ten)+". Gõ /giup để xem các lệnh.")
	}
}

func (g *GiaoDien) xuLyPhim(ctx context.Context, s thietbi.SuKien) {
	_, h := g.co()
	switch s.Phim {
	case thietbi.KyTu:
		g.nhap.Chen(s.Chu)
	case thietbi.Enter:
		g.gui(ctx)
	case thietbi.XoaLui:
		g.nhap.XoaLui()
	case thietbi.Xoa:
		g.nhap.Xoa()
	case thietbi.XoaDong:
		g.nhap.XoaHet()
	case thietbi.XoaTu:
		g.nhap.XoaTu()
	case thietbi.Trai:
		g.nhap.Trai()
	case thietbi.Phai:
		g.nhap.Phai()
	case thietbi.Dau:
		g.nhap.Dau()
	case thietbi.Cuoi:
		g.nhap.Cuoi()
	case thietbi.Len:
		g.cuon++
	case thietbi.Xuong:
		g.cuon--
	case thietbi.TrangLen:
		g.cuon += max(h-4, 1)
	case thietbi.TrangXuong:
		g.cuon -= max(h-4, 1)
	case thietbi.Esc:
		g.cuon = 0
	case thietbi.Ngat:
		g.thoat = true
	case thietbi.DoiCo:
		g.khung.VeLai()
	}
	if g.cuon <= 0 {
		g.cuon, g.moi = 0, 0
	}
}

// co trả kích thước dùng được. Bớt 1 cột vì in vào cột cuối làm một số cửa sổ tự xuống dòng.
func (g *GiaoDien) co() (int, int) {
	c, h, err := g.cs.Co()
	if err != nil || c <= 0 || h <= 0 {
		c, h = 80, 25
	}
	return max(c-1, 10), max(h, 3)
}

func mauCua(ten string) string {
	n := uint32(2166136261)
	for _, b := range []byte(ten) {
		n = (n ^ uint32(b)) * 16777619
	}
	return mauTen[n%uint32(len(mauTen))]
}

func (d *dong) ngat(c int) []string {
	if d.daNgatCo && d.rong == c {
		return d.daNgat
	}
	gio := d.luc.Local().Format("15:04") + " "
	const lui = 6
	var ra []string
	switch d.loai {
	case tinNguoi, tinToi:
		dau, mau := d.ai+": ", mauCua(d.ai)
		if d.loai == tinToi {
			dau, mau = d.ai+" (bạn): ", dam
		}
		dau = manhinh.Cat(dau, max(c-lui-4, 4))
		chu := d.chu
		if d.cho {
			chu += " …"
		}
		for i, x := range manhinh.NgatDong(chu, manhinh.Rong(dau), c-lui) {
			if i == 0 {
				ra = append(ra, mo+gio+tat+mau+dau+tat+x)
			} else {
				ra = append(ra, strings.Repeat(" ", lui)+x)
			}
		}
	default:
		mau, dau := mo, "* "
		if d.loai == canhBao {
			mau, dau = vang, "! "
		}
		for i, x := range manhinh.NgatDong(d.chu, 0, c-lui-2) {
			if i == 0 {
				ra = append(ra, mo+gio+tat+mau+dau+x)
			} else {
				ra = append(ra, strings.Repeat(" ", lui+2)+mau+x)
			}
		}
	}
	d.rong, d.daNgat, d.daNgatCo = c, ra, true
	return ra
}

func (g *GiaoDien) dauTrang(c int) string {
	tt := []string{" Phòng: " + g.tt.MaPhong, fmt.Sprintf("%d người", max(g.nguoi, 1))}
	switch {
	case !g.mang:
		tt = append(tt, "ĐANG NỐI LẠI...")
	case g.treMs >= 0:
		tt = append(tt, fmt.Sprintf("%d ms", g.treMs))
	}
	if g.ten != "" {
		tt = append(tt, "bạn là "+g.ten)
	}
	s := manhinh.Cat(strings.Join(tt, "   "), c)
	return dao + s + strings.Repeat(" ", max(c-manhinh.Rong(s), 0)) + tat
}

func (g *GiaoDien) ve() {
	c, h := g.co()
	// Ô nhập ở dưới cùng, cao tối đa 5 dòng
	nhap, hang, cot := g.nhap.Dong(c - 3)
	cao := min(len(nhap), 5, max(h-2, 1))
	tu := min(hang, len(nhap)-cao)

	giua := h - 1 - cao
	can := giua + g.cuon
	var tin []string
	for i := len(g.ds) - 1; i >= 0 && len(tin) < can; i-- {
		tin = append(append([]string(nil), g.ds[i].ngat(c)...), tin...)
	}
	if du := len(tin) - giua; g.cuon > max(du, 0) {
		g.cuon = max(du, 0) // đã tới tin đầu tiên
	}
	cuoi := len(tin) - g.cuon
	tin = tin[max(cuoi-giua, 0):cuoi]

	dong := make([]string, 0, h)
	dong = append(dong, g.dauTrang(c))
	dong = append(dong, tin...)
	for len(dong) < 1+giua {
		dong = append(dong, "")
	}
	if g.cuon > 0 && giua > 0 {
		s := " đang xem tin cũ, Esc để về cuối "
		if g.moi > 0 {
			s = fmt.Sprintf(" %d tin mới, Esc để về cuối ", g.moi)
		}
		dong[giua] = vang + dao + manhinh.Cat(s, c) + tat
	}
	for i, x := range nhap[tu : tu+cao] {
		dau := "   "
		if tu+i == 0 {
			dau = dam + " > " + tat
		}
		dong = append(dong, dau+x)
	}
	if s := g.khung.Ve(c, h, dong, 1+giua+hang-tu, 3+cot); s != "" {
		g.cs.In(s)
	}
}
