// Package ketnoi: kết nối WebSocket (RFC 6455) tối giản, chỉ dùng thư viện chuẩn.
package ketnoi

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	Chu     = 1
	NhiPhan = 2
	dongLai = 8
	goi     = 9
	dap     = 10

	toiDaNhan = 16 << 10
	hanGhi    = 10 * time.Second
)

// ErrHTTP: server từ chối ngay khi kết nối.
type ErrHTTP struct{ Ma int }

func (e ErrHTTP) Error() string { return fmt.Sprintf("server từ chối (HTTP %d)", e.Ma) }

// ErrDong: phía kia đóng kết nối.
type ErrDong struct{ Ma int }

func (e ErrDong) Error() string { return fmt.Sprintf("kết nối đã đóng (mã %d)", e.Ma) }

var errKhung = errors.New("dữ liệu WebSocket không hợp lệ")

// Chỉ bài kiểm thử mới thay hai biến này
var (
	goc      *x509.CertPool // nil = chứng chỉ gốc của máy
	timProxy = proxyCuaMay
)

type Noi struct {
	c      net.Conn
	r      *bufio.Reader
	khach  bool // phía máy khách phải che dữ liệu gửi đi
	hanDoc time.Duration
	ghi    sync.Mutex
	dong   sync.Once
}

// Mo kết nối tới địa chỉ wss://. ws:// chỉ được phép tới chính máy này (kiểm thử).
// hanDoc: quá lâu không nhận được gì thì coi như mất mạng.
func Mo(ctx context.Context, diaChi, giaoThuc string, them http.Header, hanDoc time.Duration) (*Noi, error) {
	u, err := url.Parse(diaChi)
	if err != nil {
		return nil, err
	}
	cong := u.Port()
	switch u.Scheme {
	case "wss":
		if cong == "" {
			cong = "443"
		}
	case "ws":
		if ip := net.ParseIP(u.Hostname()); ip == nil || !ip.IsLoopback() {
			return nil, errors.New("chỉ chấp nhận địa chỉ wss://")
		}
		if cong == "" {
			cong = "80"
		}
	default:
		return nil, errors.New("chỉ chấp nhận địa chỉ wss://")
	}
	c, err := noiTCP(ctx, u, net.JoinHostPort(u.Hostname(), cong))
	if err != nil {
		return nil, err
	}
	xong := false
	defer func() {
		if !xong {
			c.Close()
		}
	}()
	tho := c
	ngung := context.AfterFunc(ctx, func() { tho.Close() })
	defer ngung()
	c.SetDeadline(time.Now().Add(15 * time.Second))
	if u.Scheme == "wss" {
		t := tls.Client(c, &tls.Config{RootCAs: goc, ServerName: u.Hostname(), MinVersion: tls.VersionTLS12, NextProtos: []string{"http/1.1"}})
		if err := t.HandshakeContext(ctx); err != nil {
			return nil, err
		}
		c = t
	}

	khoa := make([]byte, 16)
	rand.Read(khoa)
	k64 := base64.StdEncoding.EncodeToString(khoa)
	h := http.Header{}
	for ten, gt := range them {
		h[ten] = gt
	}
	h.Set("Upgrade", "websocket")
	h.Set("Connection", "Upgrade")
	h.Set("Sec-WebSocket-Version", "13")
	h.Set("Sec-WebSocket-Key", k64)
	h.Set("Sec-WebSocket-Protocol", giaoThuc)
	h.Set("User-Agent", "chat-cmd")
	yc := &http.Request{Method: "GET", URL: &url.URL{Path: u.Path, RawQuery: u.RawQuery}, Host: u.Host, Header: h, ProtoMajor: 1, ProtoMinor: 1}
	if err := yc.Write(c); err != nil {
		return nil, err
	}
	r := bufio.NewReaderSize(c, 8<<10)
	tl, err := http.ReadResponse(r, yc)
	if err != nil {
		return nil, err
	}
	if tl.StatusCode != http.StatusSwitchingProtocols {
		return nil, ErrHTTP{tl.StatusCode}
	}
	if !strings.EqualFold(tl.Header.Get("Upgrade"), "websocket") || tl.Header.Get("Sec-WebSocket-Accept") != maNhan(k64) || tl.Header.Get("Sec-WebSocket-Protocol") != giaoThuc {
		return nil, errKhung
	}
	c.SetDeadline(time.Time{})
	xong = true
	return &Noi{c: c, r: r, khach: true, hanDoc: hanDoc}, nil
}

func maNhan(k string) string {
	s := sha1.Sum([]byte(k + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11")) // RFC 6455 quy định, không dùng để bảo mật
	return base64.StdEncoding.EncodeToString(s[:])
}

func noiTCP(ctx context.Context, u *url.URL, dich string) (net.Conn, error) {
	d := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 15 * time.Second}
	if u.Scheme != "wss" {
		return d.DialContext(ctx, "tcp", dich)
	}
	px, err := timProxy(&http.Request{URL: &url.URL{Scheme: "https", Host: u.Host}})
	if err != nil || px == nil {
		if err != nil {
			return nil, err
		}
		return d.DialContext(ctx, "tcp", dich)
	}
	if px.Scheme != "http" {
		return nil, fmt.Errorf("chưa hỗ trợ proxy dạng %q", px.Scheme)
	}
	cp := px.Port()
	if cp == "" {
		cp = "80"
	}
	c, err := d.DialContext(ctx, "tcp", net.JoinHostPort(px.Hostname(), cp))
	if err != nil {
		return nil, err
	}
	yc := &http.Request{Method: "CONNECT", URL: &url.URL{Opaque: dich}, Host: dich, Header: http.Header{}}
	if px.User != nil {
		mk, _ := px.User.Password()
		yc.Header.Set("Proxy-Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(px.User.Username()+":"+mk)))
	}
	c.SetDeadline(time.Now().Add(15 * time.Second))
	if err := yc.Write(c); err != nil {
		c.Close()
		return nil, err
	}
	// Đọc từng byte để không nuốt mất dữ liệu TLS phía sau
	tl, err := http.ReadResponse(bufio.NewReaderSize(motByte{c}, 16), yc)
	if err != nil || tl.StatusCode != 200 {
		c.Close()
		if err == nil {
			err = fmt.Errorf("proxy từ chối (HTTP %d)", tl.StatusCode)
		}
		return nil, err
	}
	return c, nil
}

type motByte struct{ r io.Reader }

func (m motByte) Read(p []byte) (int, error) {
	if len(p) > 1 {
		p = p[:1]
	}
	return m.r.Read(p)
}

// PhiaMayChu nhận kết nối ở phía server; chỉ dùng cho máy chủ ảo khi kiểm thử.
func PhiaMayChu(w http.ResponseWriter, yc *http.Request) (*Noi, error) {
	c, rw, err := http.NewResponseController(w).Hijack()
	if err != nil {
		return nil, err
	}
	c.SetDeadline(time.Time{})
	fmt.Fprintf(rw, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\nSec-WebSocket-Protocol: %s\r\n\r\n",
		maNhan(yc.Header.Get("Sec-WebSocket-Key")), yc.Header.Get("Sec-WebSocket-Protocol"))
	return &Noi{c: c, r: rw.Reader}, rw.Flush()
}

func (n *Noi) Gui(loai byte, d []byte) error {
	b := make([]byte, 0, len(d)+14)
	b = append(b, 0x80|loai)
	che := byte(0)
	if n.khach {
		che = 0x80
	}
	switch {
	case len(d) < 126:
		b = append(b, che|byte(len(d)))
	case len(d) < 1<<16:
		b = binary.BigEndian.AppendUint16(append(b, che|126), uint16(len(d)))
	default:
		return errKhung
	}
	if n.khach {
		var k [4]byte
		rand.Read(k[:])
		b = append(b, k[:]...)
		for i, x := range d {
			b = append(b, x^k[i&3])
		}
	} else {
		b = append(b, d...)
	}
	n.ghi.Lock()
	defer n.ghi.Unlock()
	n.c.SetWriteDeadline(time.Now().Add(hanGhi))
	_, err := n.c.Write(b)
	return err
}

// Nhan trả tin kế tiếp; tự trả lời ping và ghép các mảnh.
func (n *Noi) Nhan() (loai byte, d []byte, err error) {
	for {
		if n.hanDoc > 0 {
			n.c.SetReadDeadline(time.Now().Add(n.hanDoc))
		}
		het, l, p, err := n.khung()
		if err != nil {
			return 0, nil, err
		}
		switch l {
		case goi:
			if err := n.Gui(dap, p); err != nil {
				return 0, nil, err
			}
		case dap:
		case dongLai:
			ma := 1005
			if len(p) >= 2 {
				ma = int(binary.BigEndian.Uint16(p))
			}
			n.Gui(dongLai, p)
			n.c.Close()
			return 0, nil, ErrDong{ma}
		case Chu, NhiPhan, 0:
			if (l == 0) != (loai != 0) || len(d)+len(p) > toiDaNhan {
				return 0, nil, errKhung
			}
			if l != 0 {
				loai = l
			}
			d = append(d, p...)
			if het {
				return loai, d, nil
			}
		default:
			return 0, nil, errKhung
		}
	}
}

func (n *Noi) khung() (het bool, loai byte, d []byte, err error) {
	var h [8]byte
	if _, err = io.ReadFull(n.r, h[:2]); err != nil {
		return
	}
	het, loai = h[0]&0x80 != 0, h[0]&15
	che, dai := h[1]&0x80 != 0, uint64(h[1]&127)
	if h[0]&0x70 != 0 || che == n.khach || (loai >= 8 && (!het || dai > 125)) {
		return false, 0, nil, errKhung
	}
	switch dai {
	case 126:
		if _, err = io.ReadFull(n.r, h[:2]); err != nil {
			return
		}
		dai = uint64(binary.BigEndian.Uint16(h[:]))
	case 127:
		if _, err = io.ReadFull(n.r, h[:8]); err != nil {
			return
		}
		dai = binary.BigEndian.Uint64(h[:])
	}
	if dai > toiDaNhan {
		return false, 0, nil, errKhung
	}
	var k [4]byte
	if che {
		if _, err = io.ReadFull(n.r, k[:]); err != nil {
			return
		}
	}
	d = make([]byte, dai)
	if _, err = io.ReadFull(n.r, d); err != nil {
		return
	}
	if che {
		for i := range d {
			d[i] ^= k[i&3]
		}
	}
	return
}

// Dong chào rồi đóng.
func (n *Noi) Dong(ma int) {
	n.dong.Do(func() {
		n.Gui(dongLai, binary.BigEndian.AppendUint16(nil, uint16(ma)))
		n.c.Close()
	})
}

// Cat đóng ngay, không chào (giả lập mất mạng).
func (n *Noi) Cat() { n.c.Close() }
