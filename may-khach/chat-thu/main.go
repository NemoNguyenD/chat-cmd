// chat-thu: bản chạy thử màn hình và bộ gõ, KHÔNG cần server và không ra internet.
// Cửa sổ đầu tiên tự mở máy chủ ảo trên chính máy này kèm một người máy; mở thêm cửa sổ nữa là vào chung phòng.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"chat-cmd/internal/chay"
	"chat-cmd/internal/mayao"
	"chat-cmd/internal/phong"
)

const cong, maPhong, matKhau = "127.0.0.1:47823", "phong-thu", "0000-0000-0000-0000"

func main() {
	if m, err := mayao.MoTai(cong, nil); err == nil {
		go nguoiMay(m)
		time.Sleep(600 * time.Millisecond) // để người máy vào trước
	}
	os.Exit(chay.VaoThang("ws://"+cong, maPhong, matKhau))
}

func nguoiMay(m *mayao.May) {
	p, err := phong.Vao(context.Background(), phong.CauHinh{DiaChi: "ws://" + cong, MaPhong: maPhong, MatKhau: matKhau, MatDanh: "Người Máy"})
	if err != nil {
		return
	}
	nhip := time.NewTicker(4 * time.Second)
	noi, so := true, 0
	for {
		select {
		case s := <-p.SuKien:
			switch s.Loai {
			case phong.NguoiVao:
				p.Gui("Chào " + s.Ai + "! Cứ 4 giây tôi nói một câu để bạn thử gõ tiếng Việt lúc có tin đến. Gõ: im | nói tiếp | ngắt mạng")
			case phong.Tin:
				switch strings.ToLower(s.Chu) {
				case "im":
					noi = false
					p.Gui("Tôi im đây.")
				case "nói tiếp":
					noi = true
				case "ngắt mạng":
					go m.CatMang()
				default:
					p.Gui(fmt.Sprintf("Tôi nhận được %d ký tự: %q", utf8.RuneCountInString(s.Chu), s.Chu))
				}
			}
		case <-nhip.C:
			if noi && len(m.Phong()) > 1 {
				so++
				p.Gui(fmt.Sprintf("Câu số %d: trời hôm nay đẹp quá, bạn cứ gõ tiếp đi.", so))
			}
		}
	}
}
