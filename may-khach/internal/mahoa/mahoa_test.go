package mahoa

import (
	"bytes"
	"crypto/hkdf"
	"crypto/sha256"
	"errors"
	"strings"
	"testing"
)

const mk = "k7qm-2xrd-9vhp-4tnc"

func khoa(t *testing.T, ma, m string) *KhoaPhong {
	t.Helper()
	k, err := TaoKhoaPhong(ma, m)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestMatKhau(t *testing.T) {
	thay := map[string]bool{}
	for range 1000 {
		m := MatKhauMoi()
		if c, err := ChuanMatKhau(m); err != nil || len(c) != 16 || thay[c] {
			t.Fatal(m, err)
		}
		thay[strings.ReplaceAll(m, "-", "")] = true
	}
	a, _ := ChuanMatKhau(" K7QM 2xrd-9vhp-4tnc\r\n")
	b, _ := ChuanMatKhau(mk)
	if a != b || a == "" {
		t.Fatal("phải bỏ qua chữ hoa, dấu cách, gạch")
	}
	for _, sai := range []string{"", "123456", "k7qm-2xrd-9vhp-4tn", "k7qm-2xrd-9vhp-4tnc1", "k7qm-2xrd-9vhp-4tnư"} {
		if _, err := ChuanMatKhau(sai); err == nil {
			t.Fatal("phải từ chối", sai)
		}
	}
	for _, sai := range []string{"", "ab", "có dấu", "a/b/c", strings.Repeat("a", 33)} {
		if _, err := ChuanMaPhong(sai); err == nil {
			t.Fatal("phải từ chối", sai)
		}
	}
}

func TestKhoaPhongKhacNhau(t *testing.T) {
	a := khoa(t, "ban-be", mk)
	if b := khoa(t, "BAN-BE", mk); a.SoHieu != b.SoHieu || !bytes.Equal(a.xacThuc, b.xacThuc) {
		t.Fatal("cùng phòng phải ra cùng khóa")
	}
	for _, b := range []*KhoaPhong{khoa(t, "ban-b3", mk), khoa(t, "ban-be", "k7qm-2xrd-9vhp-4tnd")} {
		if a.SoHieu == b.SoHieu || bytes.Equal(a.xacThuc, b.xacThuc) {
			t.Fatal("khác mã hoặc mật khẩu phải ra khóa khác")
		}
	}
	if bytes.Equal(a.SoHieu[:], a.xacThuc) {
		t.Fatal("số hiệu gửi server không được trùng khóa xác thực")
	}
}

func batTay(t *testing.T, p *KhoaPhong) (a, b *Kenh, ka *KhoaTam, c1, c2 []byte) {
	t.Helper()
	ka, _ = KhoaTamMoi()
	kb, _ := KhoaTamMoi()
	moi, cu := ID{1}, ID{2}
	c1 = p.Chao1(ka, moi, cu)
	c2, b, err := p.TraLoi(kb, moi, cu, c1)
	if err != nil {
		t.Fatal(err)
	}
	if a, err = p.HoanTat(ka, moi, cu, c2); err != nil {
		t.Fatal(err)
	}
	return
}

func TestBatTayTuChoi(t *testing.T) {
	p, la := khoa(t, "ban-be", mk), khoa(t, "ban-be", "k7qm-2xrd-9vhp-4tnd")
	ka, _ := KhoaTamMoi()
	kb, _ := KhoaTamMoi()
	moi, cu := ID{1}, ID{2}
	c1 := p.Chao1(ka, moi, cu)
	loi := func(ten string, err error) {
		t.Helper()
		if !errors.Is(err, ErrXacThuc) {
			t.Fatal(ten, "phải bị từ chối")
		}
	}
	_, _, err := la.TraLoi(kb, moi, cu, c1)
	loi("khác mật khẩu", err)
	for i := range c1 {
		x := bytes.Clone(c1)
		x[i] ^= 1
		_, _, err = p.TraLoi(kb, moi, cu, x)
		loi("sửa chào 1", err)
	}
	_, _, err = p.TraLoi(kb, cu, moi, c1)
	loi("dội ngược lại", err)
	_, _, err = p.TraLoi(kb, ID{9}, cu, c1)
	loi("đổi người gửi", err)
	c2, _, _ := p.TraLoi(kb, moi, cu, c1)
	for i := range c2 {
		x := bytes.Clone(c2)
		x[i] ^= 1
		_, err = p.HoanTat(ka, moi, cu, x)
		loi("sửa chào 2", err)
	}
	kc, _ := KhoaTamMoi()
	_, err = p.HoanTat(kc, moi, cu, c2)
	loi("chào 2 của lần khác", err)
}

func TestKenhRieng(t *testing.T) {
	a, b, _, _, _ := batTay(t, khoa(t, "ban-be", mk))
	m1, m2 := a.MaHoa([]byte("mot")), a.MaHoa([]byte("hai"))
	if _, err := b.GiaiMa(m2); err == nil {
		t.Fatal("đảo thứ tự phải bị từ chối")
	}
	if d, err := b.GiaiMa(m1); err != nil || string(d) != "mot" {
		t.Fatal(err)
	}
	if _, err := b.GiaiMa(m1); err == nil {
		t.Fatal("phát lại phải bị từ chối")
	}
	if _, err := a.GiaiMa(a.MaHoa([]byte("x"))); err == nil {
		t.Fatal("dội ngược phải bị từ chối")
	}
}

// Kẻ có MẬT KHẨU và toàn bộ dữ liệu đã ghi, nhưng không có khóa tạm (đã mất khi đóng cửa sổ).
func TestCoMatKhauSauVanKhongDocDuocTinCu(t *testing.T) {
	p := khoa(t, "ban-be", mk)
	a, _, ka, c1, c2 := batTay(t, p)
	ghi := a.MaHoa([]byte("khóa gửi tin"))
	ke := khoa(t, "ban-be", mk)
	moi, cu := ID{1}, ID{2}
	// Đối chứng: ai có khóa tạm thì đọc được, chứng tỏ phép thử đúng cách
	if k, err := ke.HoanTat(ka, moi, cu, c2); err != nil {
		t.Fatal(err)
	} else if d, err := k.gui.Open(nil, soDem(0), ghi, nil); err != nil || !bytes.Contains(d, []byte("khóa gửi tin")) {
		t.Fatal("đối chứng hỏng")
	}
	thongTin := nhan + "kenh rieng " + string(ke.SoHieu[:]) + string(moi[:]) + string(cu[:]) + string(c1[:32]) + string(c2[:32])
	for ten, chung := range map[string][]byte{"toàn 0": make([]byte, 32), "khóa công khai mới": c1[:32], "khóa công khai cũ": c2[:32], "khóa phòng": ke.xacThuc} {
		ra, _ := hkdf.Key(sha256.New, chung, ke.xacThuc, thongTin, 64)
		for _, k := range [][]byte{ra[:32], ra[32:]} {
			if _, err := gcm(k).Open(nil, soDem(0), ghi, nil); err == nil {
				t.Fatal("đọc được tin cũ bằng", ten)
			}
		}
	}
}

func TestChuoi(t *testing.T) {
	p := khoa(t, "ban-be", mk)
	toi := ID{7}
	g := ChuoiMoi()
	nhan := func() *Chuoi {
		c, _, _, err := NhanChuoi(g.Xuat(), nil)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	n := nhan()
	m := func(s string) []byte {
		x, err := p.MaHoaTin(g, toi, []byte(s))
		if err != nil {
			t.Fatal(err)
		}
		return x
	}
	mo := func(c *Chuoi, x []byte) (string, uint64, error) {
		d, th, err := p.GiaiMaTin(c, toi, x)
		return string(d), th, err
	}

	m1, m2 := m("mot"), m("hai")
	if s, th, err := mo(n, m1); s != "mot" || th != 0 || err != nil {
		t.Fatal(s, th, err)
	}
	if _, _, err := mo(n, m1); !errors.Is(err, ErrTinCu) {
		t.Fatal("phát lại phải bị từ chối")
	}
	for i := range m2 {
		x := bytes.Clone(m2)
		x[i] ^= 1
		if _, _, err := mo(n, x); err == nil {
			t.Fatal("sửa byte", i, "phải bị từ chối")
		}
	}
	if _, _, err := p.GiaiMaTin(n, ID{8}, m2); err == nil {
		t.Fatal("đổi người gửi phải bị từ chối")
	}
	if s, _, err := mo(n, m2); s != "hai" || err != nil {
		t.Fatal("bản thật phải đọc được sau khi bản giả bị bỏ")
	}
	muon := nhan() // người vào muộn
	if _, _, err := mo(muon, m2); err == nil {
		t.Fatal("người vào sau không được đọc tin trước đó")
	}
	// Có khóa hiện tại rồi tua ngược số thứ tự cũng không đọc được tin trước đó
	for so := uint64(1); so <= 2; so++ {
		nguoc := *muon
		nguoc.so = so
		if _, _, err := mo(&nguoc, [][]byte{nil, m1, m2}[so]); err == nil {
			t.Fatal("khóa phải đổi sau mỗi tin")
		}
	}
	m("mat")
	m("mat")
	if s, th, _ := mo(n, m("nam")); s != "nam" || th != 2 {
		t.Fatal("phải phát hiện mất 2 tin", s, th)
	}
	// Người đã ra khỏi phòng giữ khóa cũ
	daRa := nhan()
	m("mat")
	g.DoiKhoa()
	n2, th, _, err := NhanChuoi(g.Xuat(), n)
	if err != nil || th != 1 {
		t.Fatal("phải phát hiện mất tin cuối đời khóa cũ", th, err)
	}
	moi := m("sau khi doi khoa")
	if _, _, err := mo(daRa, moi); err == nil {
		t.Fatal("người đã ra không được đọc tin mới")
	}
	if s, _, _ := mo(n2, moi); s != "sau khi doi khoa" {
		t.Fatal(s)
	}
	if _, _, _, err := NhanChuoi(n.Xuat(), n2); !errors.Is(err, ErrTinCu) {
		t.Fatal("khóa cũ phát lại phải bị từ chối")
	}
}

func TestDoDai(t *testing.T) {
	p, g := khoa(t, "ban-be", mk), ChuoiMoi()
	dai := func(n int) int {
		x, err := p.MaHoaTin(g, ID{}, make([]byte, n))
		if err != nil {
			return -1
		}
		return len(x)
	}
	if dai(1) != dai(254) || dai(254) == dai(255) {
		t.Fatal("đệm sai")
	}
	if n := dai(ToiDaTin); n < 0 || n+5 > 4096 {
		t.Fatal("tin dài nhất vượt mức server", n)
	}
	if dai(ToiDaTin+1) != -1 {
		t.Fatal("phải báo quá dài")
	}
}

func BenchmarkMaHoaTin(b *testing.B) {
	p, _ := TaoKhoaPhong("ban-be", mk)
	g := ChuoiMoi()
	d := make([]byte, 100)
	for b.Loop() {
		p.MaHoaTin(g, ID{}, d)
	}
}
