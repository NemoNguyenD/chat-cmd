// Package phong: một phòng chat. Bắt tay, đổi khóa, gửi nhận, tự nối lại.
package phong

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"net/http"
	"sort"
	"strings"
	"time"

	"chat-cmd/internal/ketnoi"
	"chat-cmd/internal/mahoa"
)

const giaoThuc = "chat-cmd.v1"

// Loại khung của server, xem đầu file may-chu/src/index.js
const (
	guiChung, guiRieng, doTre                                = 0x01, 0x02, 0x03
	chao, vao, ra, daNhan, doTreTra, loi, tinChung, tinRieng = 0x10, 0x11, 0x12, 0x13, 0x14, 0x1f, 0x20, 0x21
)

// Byte đầu của gói gửi riêng, và của nội dung sau khi giải mã
const (
	goiChao1, goiChao2, goiKenh = 1, 2, 3
	ndChu, ndMatDanh            = 1, 2
)

const (
	nhip       = 30 * time.Second // phải khớp HET_HAN của server
	hanDoc     = 75 * time.Second
	hanBatTay  = 5 * time.Second
	toiDaCho   = 50 // tin chờ gửi khi mất mạng
	goiMoiGiay = 8  // server cho 10/giây, dồn 40
	goiDon     = 30
	// ToiDaChu: số byte tối đa của một tin (trừ loại 1 + mã tin 8)
	ToiDaChu = mahoa.ToiDaTin - 9
)

type LoaiSuKien int

const (
	DaVao    LoaiSuKien = iota // đã vào phòng, Chu = mật danh của mình, So = số người khác
	NguoiVao                   // Ai
	NguoiRa                    // Ai
	Tin                        // Ai, Chu
	DaGui                      // MaTin, So = số máy đã chuyển tới
	DoiTen                     // Ai (tên mới), Chu = tên cũ
	MatMang                    // đang tự nối lại
	ThieuTin                   // Ai, So = số tin không tới
	NghiNgo                    // Chu = lý do: dữ liệu bị sửa, phát lại, máy lạ
	Dung                       // Loi: không vào được nữa
)

type SuKien struct {
	Loai  LoaiSuKien
	Ai    string
	Chu   string
	So    int
	MaTin uint32
	Loi   error
	Luc   time.Time
}

var (
	ErrDay     = errors.New("phòng đã đủ 10 người")
	ErrBanCu   = errors.New("app đã cũ, cần tải bản mới")
	ErrQuaDai  = errors.New("tin quá dài")
	ErrCho     = errors.New("đang mất mạng và đã có quá nhiều tin chờ gửi")
	ErrRong    = errors.New("không có nội dung")
	ErrMatDanh = errors.New("mật danh cần có chữ hoặc số")
	ErrDaRa    = errors.New("đã rời phòng")
	ErrMatNoi  = errors.New("đang mất mạng")
)

type CauHinh struct {
	DiaChi  string // wss://...
	MaPhong string
	MatKhau string
	MatDanh string // rỗng = tự sinh
}

type nguoi struct {
	matDanh string
	khoaTam *mahoa.KhoaTam // khác nil: mình đã chào, đang chờ trả lời
	kenh    *mahoa.Kenh
	chuoi   *mahoa.Chuoi // khác nil: đã nhận khóa, coi như đã ở trong phòng
}

type tinCho struct {
	so    uint32
	nd    []byte
	daGui bool
}

type Phong struct {
	// SuKien phải được đọc liên tục, và không gọi hàm nào của Phong ngay trong chỗ đọc nó.
	SuKien chan SuKien

	diaChi  string
	khoa    *mahoa.KhoaPhong
	huy     context.CancelFunc
	xong    chan struct{}
	viec    chan func()
	matDanh string

	// Chỉ vòng lặp chính được đụng vào các mục dưới đây
	noi      *ketnoi.Noi
	ra       chan []byte
	toi      mahoa.ID
	noiLai   string
	nguoi    map[mahoa.ID]*nguoi
	dangChao map[mahoa.ID]bool
	sanSang  bool
	daVao    bool
	chuoi    *mahoa.Chuoi
	canDoi   bool // có người rời phòng, phải đổi khóa trước tin kế tiếp
	so       uint32
	cho      []*tinCho
	daThay   map[[8]byte]bool // mã tin đã hiện, để không hiện trùng khi gửi lại
	thuTu    [][8]byte
	do       map[[8]byte]chan time.Duration
	luc      map[[8]byte]time.Time
}

// Vao nối vào phòng. Lỗi mật khẩu, phòng đầy, không có mạng... được trả ngay.
func Vao(ctx context.Context, ch CauHinh) (*Phong, error) {
	khoa, err := mahoa.TaoKhoaPhong(ch.MaPhong, ch.MatKhau)
	if err != nil {
		return nil, err
	}
	ten := MatDanhMoi()
	if ch.MatDanh != "" {
		if ten = LocMatDanh(ch.MatDanh); ten == "" {
			return nil, ErrMatDanh
		}
	}
	ctx, huy := context.WithCancel(ctx)
	p := &Phong{SuKien: make(chan SuKien, 256), diaChi: strings.TrimRight(ch.DiaChi, "/"), khoa: khoa, huy: huy, matDanh: ten,
		xong: make(chan struct{}), viec: make(chan func()), daThay: map[[8]byte]bool{}}
	if err := p.mo(ctx); err != nil {
		huy()
		return nil, err
	}
	go p.chay(ctx)
	return p, nil
}

func (p *Phong) bao(s SuKien) {
	s.Luc = time.Now()
	p.SuKien <- s
}

// goi chạy f trong vòng lặp chính.
func (p *Phong) goi(f func()) error {
	het := make(chan struct{})
	select {
	case p.viec <- func() { f(); close(het) }:
		<-het
		return nil
	case <-p.xong:
		return ErrDaRa
	}
}

// Gui gửi một tin, trả về số để khớp với sự kiện DaGui. Mất mạng thì tin chờ và tự gửi sau.
func (p *Phong) Gui(chu string) (ma uint32, err error) {
	chu = LocChu(chu)
	if chu == "" {
		return 0, ErrRong
	}
	if len(chu) > ToiDaChu {
		return 0, ErrQuaDai
	}
	if e := p.goi(func() {
		if len(p.cho) >= toiDaCho {
			err = ErrCho
			return
		}
		p.so++
		ma = p.so
		nd := make([]byte, 9, 9+len(chu))
		nd[0] = ndChu
		rand.Read(nd[1:9])
		p.cho = append(p.cho, &tinCho{so: ma, nd: append(nd, chu...)})
		p.guiCho()
	}); e != nil {
		return 0, e
	}
	return ma, err
}

// DatMatDanh đổi mật danh và báo cho cả phòng.
func (p *Phong) DatMatDanh(ten string) (string, error) {
	if ten = LocMatDanh(ten); ten == "" {
		return "", ErrMatDanh
	}
	return ten, p.goi(func() {
		p.matDanh = ten
		if p.sanSang {
			p.guiPhong(0, append([]byte{ndMatDanh}, ten...))
		}
	})
}

func (p *Phong) MatDanh() (ten string) {
	p.goi(func() { ten = p.matDanh })
	return
}

// DanhSach mật danh những người khác đang ở trong phòng.
func (p *Phong) DanhSach() (ds []string) {
	p.goi(func() {
		for id, n := range p.nguoi {
			if n.chuoi != nil {
				ds = append(ds, p.ten(id))
			}
		}
	})
	sort.Strings(ds)
	return
}

// DoTre đo thời gian đi và về tới server.
func (p *Phong) DoTre(ctx context.Context) (time.Duration, error) {
	kq := make(chan time.Duration, 1)
	var m [8]byte
	rand.Read(m[:])
	coMang := false
	if err := p.goi(func() {
		if coMang = p.noi != nil; coMang {
			p.do[m], p.luc[m] = kq, time.Now()
			p.day(doTre, m[:])
		}
	}); err != nil {
		return 0, err
	}
	if !coMang {
		return 0, ErrMatNoi
	}
	select {
	case d := <-kq:
		return d, nil
	case <-ctx.Done():
		return 0, ctx.Err()
	case <-p.xong:
		return 0, ErrDaRa
	}
}

// Thoat rời phòng và xóa khóa khỏi bộ nhớ.
func (p *Phong) Thoat() {
	p.huy()
	for {
		select {
		case <-p.xong:
			return
		case <-p.SuKien: // không để vòng lặp kẹt vì không ai đọc
		}
	}
}

// mo nối và nhận khung chào đầu tiên.
func (p *Phong) mo(ctx context.Context) error {
	h := http.Header{}
	if p.noiLai != "" {
		h.Set("X-Chat-Thay", p.noiLai)
	}
	n, err := ketnoi.Mo(ctx, p.diaChi+"/v1/"+hex.EncodeToString(p.khoa.SoHieu[:]), giaoThuc, h, hanDoc)
	var eh ketnoi.ErrHTTP
	if errors.As(err, &eh) {
		switch eh.Ma {
		case 409:
			return ErrDay
		case 426:
			return ErrBanCu
		}
	}
	if err != nil {
		return err
	}
	_, k, err := n.Nhan()
	if err != nil || len(k) < 26 || k[0] != chao || len(k) != 26+8*int(k[25]) {
		n.Cat()
		if err == nil {
			err = errors.New("server trả lời sai")
		}
		return err
	}
	p.noi, p.toi, p.noiLai = n, mahoa.ID(k[1:9]), hex.EncodeToString(k[9:25])
	p.ra = make(chan []byte, 256)
	p.nguoi, p.dangChao = map[mahoa.ID]*nguoi{}, map[mahoa.ID]bool{}
	p.chuoi, p.canDoi, p.sanSang = mahoa.ChuoiMoi(), false, false
	p.do, p.luc = map[[8]byte]chan time.Duration{}, map[[8]byte]time.Time{}
	for _, t := range p.cho {
		t.daGui = false
	}
	for i := 26; i < len(k); i += 8 {
		p.chaoToi(mahoa.ID(k[i : i+8]))
	}
	return nil
}

func (p *Phong) chay(ctx context.Context) {
	defer close(p.xong)
	defer p.huy()
	for {
		p.phien(ctx)
		p.noi, p.sanSang, p.nguoi = nil, false, nil
		if ctx.Err() != nil {
			return
		}
		p.bao(SuKien{Loai: MatMang})
		for doi := 300 * time.Millisecond; ; doi = min(doi*2, 15*time.Second) {
			if !p.nghi(ctx, doi) {
				return
			}
			err := p.mo(ctx)
			if err == nil {
				break
			}
			if errors.Is(err, ErrBanCu) {
				p.bao(SuKien{Loai: Dung, Loi: err})
				return
			}
		}
	}
}

// nghi chờ giữa hai lần nối lại, vẫn nhận lệnh của người dùng.
func (p *Phong) nghi(ctx context.Context, d time.Duration) bool {
	h := time.NewTimer(d)
	defer h.Stop()
	for {
		select {
		case <-ctx.Done():
			return false
		case <-h.C:
			return true
		case f := <-p.viec:
			f()
		}
	}
}

// phien chạy từ lúc nối được đến lúc mất kết nối.
func (p *Phong) phien(ctx context.Context) {
	n := p.noi
	vaoKhung := make(chan []byte, 64)
	het := make(chan struct{})
	defer close(het)
	defer n.Dong(1000)
	go func() {
		defer close(vaoKhung)
		for {
			l, d, err := n.Nhan()
			if err != nil {
				return
			}
			if l != ketnoi.NhiPhan {
				continue // "o" trả lời nhịp
			}
			select {
			case vaoKhung <- d:
			case <-het:
				return
			}
		}
	}()
	go ghi(n, p.ra, het)

	nhipTim := time.NewTicker(nhip)
	defer nhipTim.Stop()
	hanChao := time.NewTimer(hanBatTay)
	defer hanChao.Stop()
	p.xetSanSang(false)
	for {
		select {
		case <-ctx.Done():
			return
		case k, ok := <-vaoKhung:
			if !ok {
				return
			}
			p.xuLy(k)
		case f := <-p.viec:
			f()
		case <-nhipTim.C:
			if n.Gui(ketnoi.Chu, []byte("p")) != nil {
				return
			}
		case <-hanChao.C:
			p.xetSanSang(true)
		}
	}
}

// ghi gửi lần lượt, tự hãm để không vượt mức server cho phép.
func ghi(n *ketnoi.Noi, ra <-chan []byte, het <-chan struct{}) {
	con, luc := float64(goiDon), time.Now()
	for {
		select {
		case <-het:
			return
		case k := <-ra:
			gio := time.Now()
			con = min(goiDon, con+gio.Sub(luc).Seconds()*goiMoiGiay)
			luc = gio
			if con < 1 {
				select {
				case <-het:
					return
				case <-time.After(time.Duration((1 - con) / goiMoiGiay * float64(time.Second))):
				}
			}
			con--
			if n.Gui(ketnoi.NhiPhan, k) != nil {
				n.Cat()
				return
			}
		}
	}
}

func (p *Phong) day(loai byte, phan ...[]byte) {
	k := []byte{loai}
	for _, x := range phan {
		k = append(k, x...)
	}
	select {
	case p.ra <- k:
	default:
		p.noi.Cat() // mạng nghẽn quá lâu: nối lại cho sạch
	}
}

func (p *Phong) nghiNgo(chu string) { p.bao(SuKien{Loai: NghiNgo, Chu: chu}) }

func (p *Phong) chaoToi(id mahoa.ID) {
	k, err := mahoa.KhoaTamMoi()
	if err != nil || id == p.toi || p.nguoi[id] != nil {
		return
	}
	p.nguoi[id] = &nguoi{khoaTam: k}
	p.dangChao[id] = true
	p.day(guiRieng, id[:], []byte{goiChao1}, p.khoa.Chao1(k, p.toi, id))
}

func (p *Phong) duaKhoa(id mahoa.ID, n *nguoi) {
	p.day(guiRieng, id[:], []byte{goiKenh}, n.kenh.MaHoa(append(p.chuoi.Xuat(), p.matDanh...)))
}

// xetSanSang: chỉ bắt đầu gửi khi đã bắt tay xong với mọi người, để không ai lỡ tin đầu.
func (p *Phong) xetSanSang(hetGio bool) {
	if p.sanSang || (len(p.dangChao) > 0 && !hetGio) {
		return
	}
	if len(p.dangChao) > 0 {
		p.nghiNgo("có máy trong phòng không xác thực được, bỏ qua máy đó")
		clear(p.dangChao)
	}
	p.sanSang = true
	so := 0
	for _, n := range p.nguoi {
		if n.chuoi != nil {
			so++
		}
	}
	p.daVao = true
	p.bao(SuKien{Loai: DaVao, Chu: p.matDanh, So: so})
	p.guiCho()
}

func (p *Phong) guiCho() {
	if !p.sanSang {
		return
	}
	for _, t := range p.cho {
		if !t.daGui {
			t.daGui = true
			p.guiPhong(t.so, t.nd)
		}
	}
}

func (p *Phong) guiPhong(so uint32, nd []byte) {
	if p.canDoi {
		p.canDoi = false
		p.chuoi.DoiKhoa()
		for id, n := range p.nguoi {
			if n.kenh != nil {
				p.duaKhoa(id, n)
			}
		}
	}
	m, err := p.khoa.MaHoaTin(p.chuoi, p.toi, nd)
	if err != nil {
		return // đã kiểm độ dài ở Gui
	}
	p.day(guiChung, binary.BigEndian.AppendUint32(nil, so), m)
}

func (p *Phong) xuLy(k []byte) {
	if len(k) == 0 {
		return
	}
	than := k[1:]
	switch k[0] {
	case ra:
		if len(than) == 8 {
			p.nguoiRa(mahoa.ID(than))
		}
	case daNhan:
		if len(than) == 5 {
			p.nhanBao(binary.BigEndian.Uint32(than), int(than[4]))
		}
	case doTreTra:
		if len(than) == 8 {
			m := [8]byte(than)
			if c := p.do[m]; c != nil {
				c <- time.Since(p.luc[m])
				delete(p.do, m)
				delete(p.luc, m)
			}
		}
	case tinRieng:
		if len(than) > 9 {
			p.nhanRieng(mahoa.ID(than[:8]), than[8], than[9:])
		}
	case tinChung:
		if len(than) > 8 {
			p.nhanChung(mahoa.ID(than[:8]), than[8:])
		}
	}
	// vao: người mới tự chào, không cần làm gì. loi: chỉ xảy ra khi người nhận vừa rời phòng.
}

func (p *Phong) nguoiRa(id mahoa.ID) {
	n := p.nguoi[id]
	if n == nil {
		return
	}
	ten := p.ten(id)
	delete(p.nguoi, id)
	delete(p.dangChao, id)
	if n.kenh != nil {
		p.canDoi = true
	}
	if n.chuoi != nil && p.daVao {
		p.bao(SuKien{Loai: NguoiRa, Ai: ten})
	}
	p.xetSanSang(false)
}

func (p *Phong) nhanBao(so uint32, may int) {
	for i, t := range p.cho {
		if t.so == so && t.daGui {
			p.cho = append(p.cho[:i], p.cho[i+1:]...)
			p.bao(SuKien{Loai: DaGui, MaTin: so, So: may})
			return
		}
	}
}

func (p *Phong) nhanRieng(id mahoa.ID, loai byte, d []byte) {
	n := p.nguoi[id]
	switch loai {
	case goiChao1:
		if n != nil || id == p.toi {
			p.nghiNgo("lời chào lặp lại, đã bỏ qua")
			return
		}
		k, err := mahoa.KhoaTamMoi()
		if err != nil {
			return
		}
		tl, kenh, err := p.khoa.TraLoi(k, id, p.toi, d)
		if err != nil {
			p.nghiNgo("có máy lạ thử vào phòng mà không có mật khẩu")
			return
		}
		n = &nguoi{kenh: kenh}
		p.nguoi[id] = n
		p.day(guiRieng, id[:], []byte{goiChao2}, tl)
		p.duaKhoa(id, n)
	case goiChao2:
		if n == nil || n.khoaTam == nil {
			p.nghiNgo("lời chào lặp lại, đã bỏ qua")
			return
		}
		kenh, err := p.khoa.HoanTat(n.khoaTam, p.toi, id, d)
		if err != nil {
			p.nghiNgo("khóa của một máy bị thay đổi trên đường đi, đã từ chối")
			return
		}
		n.kenh, n.khoaTam = kenh, nil
		p.duaKhoa(id, n)
	case goiKenh:
		if n == nil || n.kenh == nil {
			return
		}
		nd, err := n.kenh.GiaiMa(d)
		if err != nil {
			p.nghiNgo("dữ liệu bị sửa hoặc phát lại, đã bỏ")
			return
		}
		moi, thieu, ten, err := mahoa.NhanChuoi(nd, n.chuoi)
		if err != nil {
			p.nghiNgo("khóa cũ bị phát lại, đã bỏ")
			return
		}
		lanDau := n.chuoi == nil
		n.chuoi = moi
		if thieu > 0 {
			p.bao(SuKien{Loai: ThieuTin, Ai: p.ten(id), So: int(thieu)})
		}
		p.datTen(id, n, string(ten), lanDau)
		if lanDau {
			delete(p.dangChao, id)
			if p.sanSang {
				p.bao(SuKien{Loai: NguoiVao, Ai: p.ten(id)})
			}
			p.xetSanSang(false)
		}
	}
}

func (p *Phong) nhanChung(id mahoa.ID, d []byte) {
	n := p.nguoi[id]
	if n == nil || n.chuoi == nil {
		return // tin gửi trước khi mình có khóa: không đọc được, đúng như thiết kế
	}
	nd, thieu, err := p.khoa.GiaiMaTin(n.chuoi, id, d)
	if err != nil {
		p.nghiNgo("tin của " + p.ten(id) + " bị sửa hoặc phát lại, đã bỏ")
		return
	}
	if thieu > 0 {
		p.bao(SuKien{Loai: ThieuTin, Ai: p.ten(id), So: int(thieu)})
	}
	switch {
	case len(nd) > 9 && nd[0] == ndChu:
		ma := [8]byte(nd[1:9])
		if p.daThay[ma] {
			return // người gửi rớt mạng nên gửi lại
		}
		p.daThay[ma] = true
		if p.thuTu = append(p.thuTu, ma); len(p.thuTu) > 1000 {
			delete(p.daThay, p.thuTu[0])
			p.thuTu = p.thuTu[1:]
		}
		if chu := LocChu(string(nd[9:])); chu != "" {
			p.bao(SuKien{Loai: Tin, Ai: p.ten(id), Chu: chu})
		}
	case len(nd) > 1 && nd[0] == ndMatDanh:
		p.datTen(id, n, string(nd[1:]), false)
	}
}

func (p *Phong) datTen(id mahoa.ID, n *nguoi, ten string, lanDau bool) {
	if ten = LocMatDanh(ten); ten == "" {
		ten = "Ẩn danh"
	}
	if ten == n.matDanh {
		return
	}
	cu := p.ten(id)
	n.matDanh = ten
	if !lanDau {
		p.bao(SuKien{Loai: DoiTen, Ai: p.ten(id), Chu: cu})
	}
}

// ten trả mật danh để hiện. Hai người trùng mật danh (kể cả trùng với mình) thì thêm đuôi để phân biệt.
func (p *Phong) ten(id mahoa.ID) string {
	n := p.nguoi[id]
	trung := strings.EqualFold(n.matDanh, p.matDanh)
	for k, x := range p.nguoi {
		trung = trung || (k != id && x.chuoi != nil && strings.EqualFold(x.matDanh, n.matDanh))
	}
	if trung {
		return n.matDanh + "#" + hex.EncodeToString(id[:2])
	}
	return n.matDanh
}
