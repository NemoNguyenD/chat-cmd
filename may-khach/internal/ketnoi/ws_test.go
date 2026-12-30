package ketnoi

import (
	"bufio"
	"bytes"
	"context"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func doiLai(w http.ResponseWriter, r *http.Request) {
	n, err := PhiaMayChu(w, r)
	if err != nil {
		return
	}
	for {
		l, d, err := n.Nhan()
		if err != nil {
			return
		}
		n.Gui(goi, []byte("x")) // máy khách phải tự trả lời, không lẫn vào tin
		n.Gui(l, d)
	}
}

func thu(t *testing.T, dc string) {
	t.Helper()
	n, err := Mo(context.Background(), dc, "gt", nil, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	for _, dai := range []int{0, 1, 125, 126, 4096, 16000} {
		d := bytes.Repeat([]byte{7}, dai)
		if err := n.Gui(NhiPhan, d); err != nil {
			t.Fatal(err)
		}
		if l, x, err := n.Nhan(); err != nil || l != NhiPhan || !bytes.Equal(x, d) {
			t.Fatal(dai, l, len(x), err)
		}
	}
	n.Dong(1000)
}

func TestTLSVaProxy(t *testing.T) {
	s := httptest.NewTLSServer(http.HandlerFunc(doiLai))
	defer s.Close()
	s.Config.ErrorLog = nil
	dc := strings.Replace(s.URL, "https", "wss", 1)
	if _, err := Mo(context.Background(), dc, "gt", nil, time.Second); err == nil {
		t.Fatal("chứng chỉ lạ phải bị từ chối")
	}
	goc = x509.NewCertPool()
	goc.AddCert(s.Certificate())
	defer func() { goc, timProxy = nil, proxyCuaMay }()
	thu(t, dc)
	if _, err := Mo(context.Background(), strings.Replace(dc, "127.0.0.1", "localhost", 1), "gt", nil, time.Second); err == nil {
		t.Fatal("chứng chỉ sai tên máy phải bị từ chối")
	}

	var qua, xacThuc string
	px := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		qua, xacThuc = r.Method+" "+r.Host, r.Header.Get("Proxy-Authorization")
		if xacThuc == "" {
			w.WriteHeader(407)
			return
		}
		d, err := net.Dial("tcp", r.Host)
		if err != nil {
			w.WriteHeader(502)
			return
		}
		c, _, _ := http.NewResponseController(w).Hijack()
		io.WriteString(c, "HTTP/1.1 200 OK\r\n\r\n")
		go io.Copy(d, c)
		go io.Copy(c, d)
	}))
	defer px.Close()
	u, _ := url.Parse(px.URL)
	timProxy = func(*http.Request) (*url.URL, error) { return u, nil }
	if _, err := Mo(context.Background(), dc, "gt", nil, time.Second); err == nil || !strings.Contains(err.Error(), "407") {
		t.Fatal("phải báo proxy từ chối", err)
	}
	u.User = url.UserPassword("a", "b")
	thu(t, dc)
	if qua != "CONNECT "+strings.TrimPrefix(s.URL, "https://") || xacThuc != "Basic YTpi" {
		t.Fatal(qua, xacThuc)
	}
}

func TestDocProxy(t *testing.T) {
	for vao, ra := range map[string]string{
		"proxy.cty:8080": "http://proxy.cty:8080", "http=a:1;https=b:2;ftp=c:3": "http://b:2", "http://p:3128": "http://p:3128",
		"https=http://b:2": "http://b:2", "http=a:1": "", "socks=a:1": "", "": "",
	} {
		u, err := docProxy(vao)
		if got := map[bool]string{true: "", false: ""}[u == nil]; u != nil {
			got = u.String()
			if got != ra {
				t.Errorf("%q -> %q, cần %q", vao, got, ra)
			}
		} else if ra != got || err != nil {
			t.Errorf("%q -> rỗng (%v), cần %q", vao, err, ra)
		}
	}
}

func TestChiNhanWSS(t *testing.T) {
	for _, dc := range []string{"ws://example.com/", "ws://10.0.0.1/", "http://127.0.0.1/", "https://a/", "a"} {
		if _, err := Mo(context.Background(), dc, "gt", nil, time.Second); err == nil {
			t.Fatal("phải từ chối", dc)
		}
	}
}

func TestTuChoiVaHetGio(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/im" {
			n, _ := PhiaMayChu(w, r)
			n.Nhan()
			return
		}
		w.WriteHeader(409)
	}))
	defer s.Close()
	dc := strings.Replace(s.URL, "http", "ws", 1)
	var e ErrHTTP
	if _, err := Mo(context.Background(), dc, "gt", nil, time.Second); !errors.As(err, &e) || e.Ma != 409 {
		t.Fatal(err)
	}
	n, err := Mo(context.Background(), dc+"/im", "gt", nil, 200*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := n.Nhan(); err == nil {
		t.Fatal("im lặng quá lâu phải coi là mất mạng")
	}
	n.Cat()
}

func TestKhungLa(t *testing.T) {
	doc := func(b ...byte) (byte, []byte, error) {
		a, z := net.Pipe()
		go func() { io.Copy(io.Discard, z) }()
		defer a.Close()
		n := &Noi{c: a, r: bufio.NewReader(bytes.NewReader(b)), khach: true}
		return n.Nhan()
	}
	if l, d, err := doc(0x02, 1, 'a', 0x89, 0, 0x80, 1, 'b'); err != nil || l != 2 || string(d) != "ab" {
		t.Fatal("ghép mảnh", l, d, err)
	}
	if _, _, err := doc(0x88, 2, 0x0f, 0xa3); !errors.Is(err, ErrDong{4003}) {
		t.Fatal(err)
	}
	for ten, b := range map[string][]byte{
		"bit dành riêng": {0xC2, 0}, "server che dữ liệu": {0x82, 0x80, 0, 0, 0, 0}, "ping dài": {0x89, 126, 0, 200},
		"mảnh không đầu": {0x80, 1, 'a'}, "loại lạ": {0x83, 0}, "quá dài": {0x82, 127, 0, 0, 0, 0, 1, 0, 0, 0}, "cụt": {0x82, 5, 'a'},
	} {
		if _, _, err := doc(b...); err == nil {
			t.Fatal("phải từ chối:", ten)
		}
	}
}

func FuzzKhung(f *testing.F) {
	f.Add([]byte{0x02, 1, 'a', 0x80, 1, 'b'})
	f.Fuzz(func(t *testing.T, b []byte) {
		a, z := net.Pipe()
		go io.Copy(io.Discard, z)
		n := &Noi{c: a, r: bufio.NewReader(bytes.NewReader(b)), khach: true}
		for {
			if _, d, err := n.Nhan(); err != nil {
				break
			} else if len(d) > toiDaNhan {
				t.Fatal("quá giới hạn")
			}
		}
		a.Close()
	})
}
