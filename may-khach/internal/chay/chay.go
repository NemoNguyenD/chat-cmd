// Package chay: phần chung của lệnh chat và bản chạy thử.
package chay

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"chat-cmd/internal/caidat"
	"chat-cmd/internal/giaodien"
	"chat-cmd/internal/ketnoi"
	"chat-cmd/internal/mahoa"
	"chat-cmd/internal/phong"
	"chat-cmd/internal/thietbi"
)

var errHuy = errors.New("đã hủy")

const HuongDan = `chat - chat ngay trong cửa sổ lệnh, chỉ người trong phòng đọc được

  chat moi          tạo phòng mới, nhận mã phòng và mật khẩu để gửi cho bạn bè
  chat <mã phòng>   vào phòng (sẽ hỏi mật khẩu)
  chat              hỏi từng bước
  chat cai-dat      cài để gõ chat ở thư mục nào cũng được (không cần quyền admin)
  chat go-bo        gỡ phần đã cài
  chat phien-ban    xem phiên bản và địa chỉ server

Trong phòng gõ /giup để xem các lệnh.
`

type may struct {
	cs   *thietbi.CuaSo
	phim chan thietbi.SuKien
}

// hoi hiện câu hỏi và đọc một dòng; an = hiện dấu * thay cho chữ.
func (m *may) hoi(cau string, an bool) (string, error) {
	m.cs.In(cau)
	var chu []rune
	for s := range m.phim {
		switch s.Phim {
		case thietbi.KyTu:
			chu = append(chu, s.Chu)
			if an {
				m.cs.In("*")
			} else {
				m.cs.In(string(s.Chu))
			}
		case thietbi.XoaLui:
			if len(chu) > 0 {
				chu = chu[:len(chu)-1]
				m.cs.In("\b \b")
			}
		case thietbi.Enter:
			m.cs.In("\r\n")
			return strings.TrimSpace(string(chu)), nil
		case thietbi.Ngat, thietbi.Esc:
			m.cs.In("\r\n")
			return "", errHuy
		}
	}
	return "", errHuy
}

func giaiThich(err error) string {
	var h ketnoi.ErrHTTP
	switch {
	case errors.Is(err, phong.ErrDay), errors.Is(err, phong.ErrBanCu), errors.Is(err, mahoa.ErrMaPhong), errors.Is(err, mahoa.ErrMatKhau):
		return err.Error()
	case errors.As(err, &h):
		return fmt.Sprintf("server từ chối (HTTP %d). Có thể mạng công ty chặn địa chỉ này, hoặc server đã hết lượt miễn phí trong ngày", h.Ma)
	}
	return "không kết nối được tới server. Hãy kiểm tra mạng; nếu là máy công ty, mạng có thể đang chặn (hỏi IT).\r\n  Chi tiết: " + err.Error()
}

// Chay chạy lệnh chat, trả mã thoát.
func Chay(diaChi, phienBan string, ts []string) int {
	if len(ts) > 1 || len(ts) == 1 && (strings.HasPrefix(ts[0], "-") || ts[0] == "giup" || ts[0] == "/?") {
		fmt.Print(HuongDan)
		return 0
	}
	if len(ts) == 1 {
		var s string
		var err error
		switch strings.ToLower(ts[0]) {
		case "cai-dat":
			s, err = caidat.Cai()
		case "go-bo":
			s, err = caidat.Go()
		case "phien-ban":
			s = "chat " + phienBan + "\nServer: " + diaChi
		}
		if err != nil {
			fmt.Println("Không làm được:", err)
			return 1
		}
		if s != "" {
			fmt.Println(s)
			return 0
		}
	}
	if diaChi == "" {
		fmt.Println("Bản này chưa gắn địa chỉ server.")
		return 1
	}
	ctx, huy := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer huy()
	cs, err := thietbi.Mo()
	if err != nil {
		fmt.Println("Không chạy được:", err)
		return 1
	}
	defer cs.Dong()
	m := &may{cs, make(chan thietbi.SuKien, 1024)}
	go cs.Doc(m.phim)

	ma, moi := "", false
	if len(ts) == 1 {
		ma = ts[0]
	} else if ma, err = m.hoi("Mã phòng (Enter để tạo phòng mới): ", false); err != nil {
		return 1
	}
	if ma == "" || strings.EqualFold(ma, "moi") {
		ma, moi = mahoa.MaPhongMoi(), true
	}
	if ma, err = mahoa.ChuanMaPhong(ma); err != nil {
		cs.In("Không vào được: " + err.Error() + ".\r\n")
		return m.cho(ts, 1)
	}
	mk := mahoa.MatKhauMoi()
	for !moi {
		if mk, err = m.hoi("Mật khẩu phòng: ", true); err != nil {
			return 1
		}
		if _, err = mahoa.ChuanMatKhau(mk); err == nil {
			break
		}
		cs.In("Chưa đúng: " + err.Error() + ".\r\n")
	}
	return m.cho(ts, m.vao(ctx, diaChi, ma, mk, moi))
}

// cho giữ cửa sổ lại khi có lỗi mà người dùng mở app bằng cách nhấp đúp.
func (m *may) cho(ts []string, kq int) int {
	if kq != 0 && len(ts) == 0 {
		m.hoi("Nhấn Enter để đóng.", false)
	}
	return kq
}

func (m *may) vao(ctx context.Context, diaChi, ma, mk string, moi bool) int {
	m.cs.In("Đang vào phòng " + ma + "...\r\n")
	p, err := phong.Vao(ctx, phong.CauHinh{DiaChi: diaChi, MaPhong: ma, MatKhau: mk})
	if err != nil {
		if ctx.Err() == nil {
			m.cs.In("Không vào được: " + giaiThich(err) + ".\r\n")
		}
		return 1
	}
	defer p.Thoat()
	if err := giaodien.Chay(ctx, m.cs, m.phim, p, p.SuKien, giaodien.ThongTin{MaPhong: ma, MatKhau: mk, MoiTao: moi}); err != nil {
		m.cs.In("Đã dừng: " + giaiThich(err) + ".\r\n")
		return 1
	}
	return 0
}

// VaoThang vào phòng với mật khẩu cho sẵn; dùng cho bản chạy thử.
func VaoThang(diaChi, ma, mk string) int {
	ctx, huy := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer huy()
	cs, err := thietbi.Mo()
	if err != nil {
		fmt.Println("Không chạy được:", err)
		return 1
	}
	defer cs.Dong()
	m := &may{cs, make(chan thietbi.SuKien, 1024)}
	go cs.Doc(m.phim)
	return m.cho(nil, m.vao(ctx, diaChi, ma, mk, false))
}
