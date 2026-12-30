// Package mayao: máy chủ ảo nói cùng giao thức với may-chu, chỉ dùng khi kiểm thử và trong bản chạy thử chat-thu.
// Nó ghi lại mọi byte đi qua và có thể "chơi xấu": sửa, giấu, phát lại, giả mạo.
package mayao

import (
	"crypto/rand"
	"net"
	"net/http"
	"sync"

	"chat-cmd/internal/ketnoi"
)

type ID = [8]byte

type May struct {
	phucVuHTTP http.Server
	cong       net.Listener
	mu         sync.Mutex
	phong      map[string]map[ID]*ketnoi.Noi
	ghi        []byte
	// Loc nhận khung sắp giao (đã có id người gửi), trả các khung sẽ giao thật. nil = giao bình thường.
	Loc func(tu, toi ID, khung []byte) [][]byte
	// Day: đường dẫn mọi lần vào phòng
	Duong []string
}

// Mo mở máy chủ trên một cổng trống của chính máy này.
func Mo() *May {
	m, err := MoTai("127.0.0.1:0", nil)
	if err != nil {
		panic(err)
	}
	return m
}

// MoTai mở ở địa chỉ cho trước; boc (nếu có) bọc ngoài bộ xử lý.
func MoTai(dc string, boc func(http.Handler) http.Handler) (*May, error) {
	l, err := net.Listen("tcp", dc)
	if err != nil {
		return nil, err
	}
	m := &May{phong: map[string]map[ID]*ketnoi.Noi{}, cong: l}
	m.phucVuHTTP.Handler = http.HandlerFunc(m.phucVu)
	if boc != nil {
		m.phucVuHTTP.Handler = boc(m.phucVuHTTP.Handler)
	}
	go m.phucVuHTTP.Serve(l)
	return m, nil
}

func (m *May) Close() { m.phucVuHTTP.Close(); m.CatMang() }

func (m *May) DiaChi() string { return "ws://" + m.cong.Addr().String() }

// GhiDuoc trả mọi dữ liệu server đã thấy (nhận và gửi).
func (m *May) GhiDuoc() []byte {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]byte(nil), m.ghi...)
}

func (m *May) DatLoc(f func(tu, toi ID, khung []byte) [][]byte) {
	m.mu.Lock()
	m.Loc = f
	m.mu.Unlock()
}

// Gui đẩy thẳng một khung tới mọi người trong mọi phòng.
func (m *May) Gui(k []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range m.phong {
		for _, n := range p {
			n.Gui(ketnoi.NhiPhan, k)
		}
	}
}

// Phong trả id mọi người đang nối.
func (m *May) Phong() (ds []ID) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range m.phong {
		for id := range p {
			ds = append(ds, id)
		}
	}
	return
}

// CatMang cắt mọi kết nối như khi rớt mạng.
func (m *May) CatMang() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range m.phong {
		for _, n := range p {
			n.Cat()
		}
	}
}

func (m *May) giao(n *ketnoi.Noi, tu, toi ID, k []byte) {
	ds := [][]byte{k}
	if m.Loc != nil {
		ds = m.Loc(tu, toi, k)
	}
	for _, x := range ds {
		m.ghi = append(m.ghi, x...)
		n.Gui(ketnoi.NhiPhan, x)
	}
}

func noi(phan ...[]byte) (ra []byte) {
	for _, p := range phan {
		ra = append(ra, p...)
	}
	return
}

func (m *May) phucVu(w http.ResponseWriter, yc *http.Request) {
	n, err := ketnoi.PhiaMayChu(w, yc)
	if err != nil {
		return
	}
	defer n.Cat()
	var toi ID
	rand.Read(toi[:])
	lai := make([]byte, 16)
	m.mu.Lock()
	m.ghi = append(m.ghi, yc.URL.Path...)
	m.Duong = append(m.Duong, yc.URL.Path)
	p := m.phong[yc.URL.Path]
	if p == nil {
		p = map[ID]*ketnoi.Noi{}
		m.phong[yc.URL.Path] = p
	}
	k := noi([]byte{0x10}, toi[:], lai, []byte{byte(len(p))})
	for id := range p {
		k = append(k, id[:]...)
	}
	n.Gui(ketnoi.NhiPhan, k)
	for _, x := range p {
		x.Gui(ketnoi.NhiPhan, noi([]byte{0x11}, toi[:]))
	}
	p[toi] = n
	m.mu.Unlock()
	for {
		l, d, err := n.Nhan()
		m.mu.Lock()
		if err != nil {
			delete(p, toi)
			for _, x := range p {
				x.Gui(ketnoi.NhiPhan, noi([]byte{0x12}, toi[:]))
			}
			m.mu.Unlock()
			return
		}
		m.ghi = append(m.ghi, d...)
		switch {
		case l == ketnoi.Chu:
			n.Gui(ketnoi.Chu, []byte("o"))
		case d[0] == 1:
			for id, x := range p {
				if id != toi {
					m.giao(x, toi, id, noi([]byte{0x20}, toi[:], d[5:]))
				}
			}
			n.Gui(ketnoi.NhiPhan, noi([]byte{0x13}, d[1:5], []byte{byte(len(p) - 1)}))
		case d[0] == 2:
			id := ID(d[1:9])
			if x := p[id]; x != nil {
				m.giao(x, toi, id, noi([]byte{0x21}, toi[:], d[9:]))
			}
		case d[0] == 3:
			n.Gui(ketnoi.NhiPhan, noi([]byte{0x14}, d[1:]))
		}
		m.mu.Unlock()
	}
}
