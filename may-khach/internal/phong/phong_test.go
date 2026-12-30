package phong

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"chat-cmd/internal/mahoa"
	"chat-cmd/internal/mayao"
)

const mk, mkSai = "k7qm-2xrd-9vhp-4tnc", "k7qm-2xrd-9vhp-4tnd"

type khach struct {
	*Phong
	t *testing.T
}

func vaoPhong(t *testing.T, dc, matKhau, ten string) khach {
	t.Helper()
	p, err := Vao(context.Background(), CauHinh{DiaChi: dc, MaPhong: "ban-be", MatKhau: matKhau, MatDanh: ten})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Thoat)
	k := khach{p, t}
	k.doi(DaVao)
	return k
}

// doi chờ sự kiện loại l, bỏ qua các loại vô hại khác; gặp NghiNgo ngoài ý muốn thì lỗi.
func (k khach) doi(l LoaiSuKien) SuKien {
	k.t.Helper()
	han := time.After(8 * time.Second)
	for {
		select {
		case s := <-k.SuKien:
			if s.Loai == l {
				return s
			}
			if s.Loai == NghiNgo || s.Loai == ThieuTin {
				k.t.Fatalf("ngoài ý muốn: %+v", s)
			}
		case <-han:
			k.t.Fatalf("hết giờ chờ sự kiện %d", l)
		}
	}
}

func (k khach) imLang(d time.Duration, l ...LoaiSuKien) {
	k.t.Helper()
	han := time.After(d)
	for {
		select {
		case s := <-k.SuKien:
			for _, x := range l {
				if s.Loai == x {
					k.t.Fatalf("không được có sự kiện này: %+v", s)
				}
			}
		case <-han:
			return
		}
	}
}

func (k khach) noi(s string) {
	k.t.Helper()
	if _, err := k.Gui(s); err != nil {
		k.t.Fatal(err)
	}
}

func (k khach) nghe(ai, chu string) {
	k.t.Helper()
	if s := k.doi(Tin); s.Ai != ai || s.Chu != chu {
		k.t.Fatalf("cần %q: %q, nhận %q: %q", ai, chu, s.Ai, s.Chu)
	}
}

func coLo(t *testing.T, ghi []byte, cam ...string) {
	t.Helper()
	for _, c := range cam {
		b := []byte(c)
		for kieu, x := range map[string][]byte{"chữ": b, "hex": []byte(hex.EncodeToString(b)), "base64": []byte(base64.StdEncoding.EncodeToString(b)[:len(b)/3*4])} {
			if bytes.Contains(ghi, x) {
				t.Errorf("LỘ %q dạng %s trong dữ liệu server thấy", c, kieu)
			}
		}
	}
}

// Kịch bản chung, chạy cả trên máy chủ ảo lẫn máy giả lập Cloudflare.
func kichBan(t *testing.T, dc string, ghi func() []byte) {
	a := vaoPhong(t, dc, mk, "Cáo Bạc")
	b := vaoPhong(t, dc, mk, "Sói Đêm")
	if s := a.doi(NguoiVao); s.Ai != "Sói Đêm" {
		t.Fatal(s)
	}
	c := vaoPhong(t, dc, mk, "Hổ Lửa")
	a.doi(NguoiVao)
	b.doi(NguoiVao)
	if ds := strings.Join(c.DanhSach(), ","); ds != "Cáo Bạc,Sói Đêm" {
		t.Fatal(ds)
	}
	bi := "Bí mật: tối nay 7 giờ ở quán cũ 🦊"
	a.noi(bi)
	b.nghe("Cáo Bạc", bi)
	c.nghe("Cáo Bạc", bi)
	if s := a.doi(DaGui); s.So != 2 {
		t.Fatal(s)
	}
	dai := strings.Repeat("ộ", ToiDaChu/3)
	b.noi(dai)
	a.nghe("Sói Đêm", dai)
	c.nghe("Sói Đêm", dai)
	for i := range 40 {
		c.noi(fmt.Sprint("tin số ", i))
	}
	for i := range 40 {
		a.nghe("Hổ Lửa", fmt.Sprint("tin số ", i))
	}
	if _, err := a.DatMatDanh("Rồng Tím"); err != nil {
		t.Fatal(err)
	}
	if s := c.doi(DoiTen); s.Ai != "Rồng Tím" || s.Chu != "Cáo Bạc" {
		t.Fatal(s)
	}
	c.Thoat()
	if s := a.doi(NguoiRa); s.Ai != "Hổ Lửa" {
		t.Fatal(s)
	}
	a.noi("sau khi Hổ Lửa ra")
	for s := b.doi(Tin); s.Chu != "sau khi Hổ Lửa ra"; s = b.doi(Tin) {
	}
	if d, err := a.DoTre(context.Background()); err != nil || d < 0 { // đồng hồ Windows có thể cho ra đúng 0
		t.Fatal(d, err)
	}
	g := ghi()
	if len(g) < 20000 {
		t.Fatal("ghi thiếu dữ liệu", len(g))
	}
	coLo(t, g, "Bí mật", "quán cũ", bi, "Cáo Bạc", "Sói Đêm", "Hổ Lửa", "Rồng Tím", "tin số", "ộộộộ", "ban-be", mk, strings.ReplaceAll(mk, "-", ""))
}

func TestKichBanMayAo(t *testing.T) {
	m := mayao.Mo()
	defer m.Close()
	kichBan(t, m.DiaChi(), m.GhiDuoc)
}

func TestSaiMatKhau(t *testing.T) {
	m := mayao.Mo()
	defer m.Close()
	a, b := vaoPhong(t, m.DiaChi(), mk, "A1"), vaoPhong(t, m.DiaChi(), mkSai, "B1")
	a.noi("riêng tư")
	b.imLang(300*time.Millisecond, Tin, NguoiVao)
	if len(b.DanhSach())+len(a.DanhSach()) != 0 {
		t.Fatal("không được thấy nhau")
	}
	if _, err := Vao(context.Background(), CauHinh{DiaChi: m.DiaChi(), MaPhong: "ban-be", MatKhau: "matkhau123"}); !errors.Is(err, mahoa.ErrMatKhau) {
		t.Fatal(err)
	}
}

// Server xấu dồn người sai mật khẩu vào chung phòng.
func TestServerTronPhong(t *testing.T) {
	m, _ := mayao.MoTai("127.0.0.1:0", func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { r.URL.Path = "/v1/chung"; h.ServeHTTP(w, r) })
	})
	defer m.Close()
	a := vaoPhong(t, m.DiaChi(), mk, "A1")
	p, err := Vao(context.Background(), CauHinh{DiaChi: m.DiaChi(), MaPhong: "ban-be", MatKhau: mkSai, MatDanh: "Kẻ lạ"})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Thoat()
	if s := a.doi(NghiNgo); !strings.Contains(s.Chu, "không có mật khẩu") {
		t.Fatal(s)
	}
	a.noi("riêng tư")
	khach{p, t}.imLang(500*time.Millisecond, Tin, NguoiVao)
	a.imLang(100*time.Millisecond, NguoiVao)
}

func TestServerSuaTin(t *testing.T) {
	m := mayao.Mo()
	defer m.Close()
	a, b := vaoPhong(t, m.DiaChi(), mk, "A1"), vaoPhong(t, m.DiaChi(), mk, "B1")
	a.doi(NguoiVao)
	// Sửa
	m.DatLoc(func(_, _ mayao.ID, k []byte) [][]byte { x := bytes.Clone(k); x[len(x)-1] ^= 1; return [][]byte{x} })
	a.noi("một")
	b.doi(NghiNgo)
	// Phát lại
	m.DatLoc(func(_, _ mayao.ID, k []byte) [][]byte { return [][]byte{k, k} })
	a.noi("hai")
	if s := b.doi2(ThieuTin); s.So != 1 {
		t.Fatal(s)
	}
	b.nghe("A1", "hai")
	b.doi(NghiNgo)
	// Giấu
	m.DatLoc(func(_, _ mayao.ID, k []byte) [][]byte { return nil })
	a.noi("ba")
	a.noi("bốn")
	a.doi(DaGui)
	a.doi(DaGui)
	a.doi(DaGui)
	a.doi(DaGui)
	m.DatLoc(nil)
	a.noi("năm")
	if s := b.doi2(ThieuTin); s.So != 2 {
		t.Fatal(s)
	}
	b.nghe("A1", "năm")
}

func (k khach) doi2(l LoaiSuKien) SuKien {
	k.t.Helper()
	select {
	case s := <-k.SuKien:
		if s.Loai != l {
			k.t.Fatalf("cần %d, nhận %+v", l, s)
		}
		return s
	case <-time.After(5 * time.Second):
		k.t.Fatal("hết giờ")
		return SuKien{}
	}
}

// Server đổi khóa công khai để đứng giữa: phải bị phát hiện, không ai đọc được gì.
func TestServerDungGiua(t *testing.T) {
	for _, chao := range []byte{goiChao1, goiChao2} {
		m := mayao.Mo()
		gia, _ := mahoa.KhoaTamMoi()
		khoaKhac, _ := mahoa.TaoKhoaPhong("ban-be", mkSai) // server không có mật khẩu thật
		m.DatLoc(func(tu, toi mayao.ID, k []byte) [][]byte {
			if k[0] == tinRieng && k[9] == chao {
				x := append(bytes.Clone(k[:10]), khoaKhac.Chao1(gia, mahoa.ID(tu), mahoa.ID(toi))...)
				return [][]byte{x}
			}
			return [][]byte{k}
		})
		a := vaoPhong(t, m.DiaChi(), mk, "A1")
		b, err := Vao(context.Background(), CauHinh{DiaChi: m.DiaChi(), MaPhong: "ban-be", MatKhau: mk, MatDanh: "B1"})
		if err != nil {
			t.Fatal(err)
		}
		if chao == goiChao1 {
			a.doi(NghiNgo)
		} else {
			khach{b, t}.doi(NghiNgo)
		}
		a.noi("riêng tư")
		khach{b, t}.imLang(300*time.Millisecond, Tin)
		if len(a.DanhSach()) != 0 {
			t.Fatal("không được nhận người chưa xác thực")
		}
		b.Thoat()
		m.Close()
	}
}

// Người đã ra khỏi phòng, dù bắt tay với server để lấy dữ liệu, cũng không đọc được tin sau đó.
func TestNguoiDaRaKhongDocDuoc(t *testing.T) {
	m := mayao.Mo()
	defer m.Close()
	var mu sync.Mutex
	var khung [][]byte
	m.DatLoc(func(_, _ mayao.ID, k []byte) [][]byte {
		if k[0] == tinChung {
			mu.Lock()
			khung = append(khung, bytes.Clone(k[9:]))
			mu.Unlock()
		}
		return [][]byte{k}
	})
	a, b := vaoPhong(t, m.DiaChi(), mk, "A1"), vaoPhong(t, m.DiaChi(), mk, "B1")
	c := vaoPhong(t, m.DiaChi(), mk, "C1")
	a.doi(NguoiVao)
	a.doi(NguoiVao)
	var giu mahoa.Chuoi // khóa của A mà C lén giữ lại
	c.goi(func() { giu = *c.nguoi[a.toi].chuoi })
	thu := func() (string, error) {
		mu.Lock()
		defer mu.Unlock()
		k := khung[len(khung)-1]
		s := giu
		d, _, err := c.khoa.GiaiMaTin(&s, a.toi, k)
		return string(d), err
	}
	a.noi("lúc C còn ở đây")
	b.nghe("A1", "lúc C còn ở đây")
	if d, err := thu(); err != nil || !strings.Contains(d, "lúc C còn ở đây") {
		t.Fatal("đối chứng hỏng: C đang trong phòng thì phải đọc được", err)
	}
	c.Thoat()
	a.doi(NguoiRa)
	a.noi("C đi rồi")
	b.nghe("A1", "C đi rồi")
	if d, err := thu(); err == nil {
		t.Fatal("C vẫn đọc được:", d)
	}
}

func TestServerPhatLaiLoiChao(t *testing.T) {
	m := mayao.Mo()
	defer m.Close()
	var mu sync.Mutex
	var cu [][]byte
	m.DatLoc(func(_, _ mayao.ID, k []byte) [][]byte {
		mu.Lock()
		cu = append(cu, bytes.Clone(k))
		mu.Unlock()
		return [][]byte{k}
	})
	a, b := vaoPhong(t, m.DiaChi(), mk, "A1"), vaoPhong(t, m.DiaChi(), mk, "B1")
	a.doi(NguoiVao)
	m.DatLoc(nil)
	mu.Lock()
	for _, k := range cu {
		m.Gui(k)
	}
	mu.Unlock()
	a.imLang(300*time.Millisecond, NguoiVao, Tin, DoiTen)
	b.noi("B vẫn còn đó") // lời chào phát lại không được đẩy B ra hay thay khóa của B
	a.ngheDu("B1", "B vẫn còn đó")
	a.noi("vẫn chạy tốt")
	b.ngheDu("A1", "vẫn chạy tốt")
}

// ngheDu như nghe nhưng cho phép có cảnh báo NghiNgo xen vào.
func (k khach) ngheDu(ai, chu string) {
	k.t.Helper()
	han := time.After(8 * time.Second)
	for {
		select {
		case s := <-k.SuKien:
			if s.Loai == Tin {
				if s.Ai != ai || s.Chu != chu {
					k.t.Fatalf("%+v", s)
				}
				return
			}
		case <-han:
			k.t.Fatalf("không nghe được %q", chu)
		}
	}
}

func TestRotMang(t *testing.T) {
	m := mayao.Mo()
	defer m.Close()
	a, b := vaoPhong(t, m.DiaChi(), mk, "A1"), vaoPhong(t, m.DiaChi(), mk, "B1")
	a.doi(NguoiVao)
	m.CatMang()
	a.doi(MatMang)
	for i := range 5 {
		a.noi(fmt.Sprint("lúc mất mạng ", i))
	}
	a.doi(DaVao)
	// Tin chờ được gửi ngay khi mình vào lại; đợi cả hai vào rồi thử tiếp
	for range 50 {
		if len(a.DanhSach()) == 1 && len(b.DanhSach()) == 1 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	a.noi("đã nối lại")
	thay := map[string]int{}
	for thay["đã nối lại"] == 0 {
		thay[b.doi(Tin).Chu]++
	}
	for k, n := range thay {
		if n != 1 {
			t.Fatal("tin hiện trùng", k, n)
		}
	}
	for con := 1; con > 0; time.Sleep(20 * time.Millisecond) { // chờ server báo đã nhận hết tin trước
		a.goi(func() { con = len(a.cho) })
	}
	for range 50 {
		if _, err := a.Gui("x"); err != nil {
			t.Fatal(err)
		}
	}
}

// Tin đã tới người nhận nhưng mất mạng trước khi có báo nhận: gửi lại, không hiện hai lần.
func TestGuiLaiKhongTrung(t *testing.T) {
	m := mayao.Mo()
	defer m.Close()
	a, b := vaoPhong(t, m.DiaChi(), mk, "A1"), vaoPhong(t, m.DiaChi(), mk, "B1")
	a.doi(NguoiVao)
	a.goi(func() {
		a.so++
		nd := append([]byte{ndChu, 1, 2, 3, 4, 5, 6, 7, 8}, "một lần thôi"...)
		a.cho = append(a.cho, &tinCho{so: a.so, nd: nd}, &tinCho{so: a.so + 1, nd: nd})
		a.so++
		a.guiCho()
	})
	b.nghe("A1", "một lần thôi")
	b.imLang(300*time.Millisecond, Tin)
}

// Người gửi dùng app đã sửa để gửi ký tự phá màn hình: phía nhận phải tự lọc.
func TestNguoiGuiPhaManHinh(t *testing.T) {
	m := mayao.Mo()
	defer m.Close()
	a, b := vaoPhong(t, m.DiaChi(), mk, "A1"), vaoPhong(t, m.DiaChi(), mk, "B1")
	a.doi(NguoiVao)
	a.goi(func() {
		a.guiPhong(0, append([]byte{ndChu, 1, 2, 3, 4, 5, 6, 7, 8}, "\x1b[2Jxóa\x07 màn\nhình"...))
		a.guiPhong(0, append([]byte{ndMatDanh}, "\x1b[31mXấu\x07"...))
	})
	b.nghe("A1", "[2Jxóa màn hình")
	if s := b.doi(DoiTen); s.Ai != "31mXấu" {
		t.Fatalf("%q", s.Ai)
	}
}

func TestMatDanh(t *testing.T) {
	m := mayao.Mo()
	defer m.Close()
	thay := map[string]bool{}
	for range 2000 {
		s := MatDanhMoi()
		if LocMatDanh(s) != s {
			t.Fatal("mật danh sinh ra không hợp lệ", s)
		}
		thay[s] = true
	}
	if len(thay) < 800 {
		t.Fatal("ít biến thể quá", len(thay))
	}
	a := vaoPhong(t, m.DiaChi(), mk, "") // không đặt tên: app tự sinh
	if a.MatDanh() == "" {
		t.Fatal("ai cũng phải có mật danh")
	}
	b, c := vaoPhong(t, m.DiaChi(), mk, "Cáo Bạc"), vaoPhong(t, m.DiaChi(), mk, "cáo bạc")
	a.doi(NguoiVao)
	a.doi(NguoiVao)
	ds := a.DanhSach()
	if len(ds) != 2 || ds[0] == ds[1] || !strings.Contains(ds[0], "#") || !strings.Contains(ds[1], "#") {
		t.Fatal("trùng mật danh phải phân biệt được", ds)
	}
	b.doi(NguoiVao)
	c.noi("tôi nè")
	if s := b.doi(Tin); !strings.HasPrefix(s.Ai, "cáo bạc#") {
		t.Fatal("người trùng mật danh với mình phải có đuôi", s)
	}
	for _, sai := range []string{" ", "\x1b[31m", "---", "\u202e"} {
		if _, err := a.DatMatDanh(sai); err == nil && sai != "\x1b[31m" {
			t.Fatalf("phải từ chối %q", sai)
		}
	}
	if s := LocMatDanh("\x1b[31mĐỏ\u202e\n x"); s != "31mĐỏ x" {
		t.Fatalf("%q", s)
	}
}

func TestLocChu(t *testing.T) {
	for vao, ra := range map[string]string{
		"\x1b[2J\x1b]0;hack\x07xin chào": "[2J]0;hackxin chào", "a\nb\r\nc\td": "a b  c d", "\u202eđảo\u2066": "đảo",
		"👨‍👩‍👧 ok": "👨‍👩‍👧 ok", "\u009b31m": "31m", "tiếng Việt: ộ ữ ẵ": "tiếng Việt: ộ ữ ẵ", "a\xffb": "a\uFFFDb", "\u200b": "",
	} {
		if got := LocChu(vao); got != ra {
			t.Errorf("%q -> %q, cần %q", vao, got, ra)
		}
	}
}

// ---- Máy giả lập Cloudflare thật ----

// ghiLai đứng giữa app và máy giả lập, ghi mọi byte server gửi ra và nhận vào.
func ghiLai(t *testing.T, dich string) (string, func() []byte) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	var mu sync.Mutex
	var g []byte
	chep := func(w, r net.Conn) {
		defer w.Close()
		b := make([]byte, 32<<10)
		for {
			n, err := r.Read(b)
			mu.Lock()
			g = append(g, b[:n]...)
			mu.Unlock()
			if n > 0 {
				w.Write(b[:n])
			}
			if err != nil {
				return
			}
		}
	}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			s, err := net.Dial("tcp", dich)
			if err != nil {
				c.Close()
				continue
			}
			go chep(s, c)
			go chep(c, s)
		}
	}()
	return "ws://" + l.Addr().String(), func() []byte { mu.Lock(); defer mu.Unlock(); return bytes.Clone(g) }
}

func TestMayGiaLapCloudflare(t *testing.T) {
	thuMuc, _ := filepath.Abs("../../../may-chu")
	js := filepath.Join(thuMuc, "node_modules", "wrangler", "bin", "wrangler.js")
	if _, err := os.Stat(js); err != nil {
		t.Skip("chưa có máy giả lập: vào may-chu chạy npm install")
	}
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	dc := l.Addr().String()
	l.Close()
	_, cong, _ := net.SplitHostPort(dc)
	lenh := exec.Command("node", js, "dev", "--ip", "127.0.0.1", "--port", cong, "--inspector-port", "0", "--persist-to", t.TempDir())
	lenh.WaitDelay = 5 * time.Second
	lenh.Dir = thuMuc
	lenh.Env = append(os.Environ(), "WRANGLER_SEND_METRICS=false", "WRANGLER_HIDE_BANNER=true", "CI=1")
	lenh.Stdout, lenh.Stderr = io.Discard, io.Discard
	if err := lenh.Start(); err != nil {
		t.Skip("không có Node.js")
	}
	defer func() {
		if runtime.GOOS == "windows" {
			exec.Command("taskkill", "/pid", fmt.Sprint(lenh.Process.Pid), "/t", "/f").Run()
		} else {
			lenh.Process.Signal(os.Interrupt)
		}
		lenh.Wait()
	}()
	for i := 0; ; i++ {
		if r, err := http.Get("http://" + dc + "/"); err == nil {
			r.Body.Close()
			break
		}
		if i > 120 {
			t.Fatal("máy giả lập không mở được")
		}
		time.Sleep(250 * time.Millisecond)
	}
	ws, ghi := ghiLai(t, dc)
	t.Run("kịch bản đầy đủ", func(t *testing.T) { kichBan(t, ws, ghi) })
	t.Run("10 người vào cùng lúc, người 11 bị từ chối", func(t *testing.T) {
		ds := make([]*Phong, 10)
		var wg sync.WaitGroup
		for i := range ds {
			wg.Go(func() {
				p, err := Vao(context.Background(), CauHinh{DiaChi: ws, MaPhong: "dong-nguoi", MatKhau: mk})
				if err != nil {
					t.Error(err)
					return
				}
				ds[i] = p
			})
		}
		wg.Wait()
		if t.Failed() {
			return
		}
		defer func() {
			for _, p := range ds {
				p.Thoat()
			}
		}()
		du := func() bool {
			for _, p := range ds {
				if len(p.DanhSach()) != 9 {
					return false
				}
			}
			return true
		}
		for i := 0; !du(); i++ {
			if i > 100 {
				for _, p := range ds {
					t.Log(p.DanhSach())
				}
				t.Fatal("chưa thấy đủ nhau")
			}
			time.Sleep(100 * time.Millisecond)
		}
		if _, err := Vao(context.Background(), CauHinh{DiaChi: ws, MaPhong: "dong-nguoi", MatKhau: mk}); !errors.Is(err, ErrDay) {
			t.Fatal(err)
		}
		ds[0].Gui("chào cả phòng")
		for _, p := range ds[1:] {
			for s := range p.SuKien {
				if s.Loai == NghiNgo || s.Loai == ThieuTin {
					t.Fatalf("%+v", s)
				}
				if s.Loai == Tin {
					break
				}
			}
		}
	})
}
