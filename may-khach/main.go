// Lệnh chat: chat trong cửa sổ lệnh, mã hóa đầu cuối.
package main

import (
	_ "embed"
	"os"
	"strings"

	"chat-cmd/internal/chay"
)

// Địa chỉ server, do dua-server-len.ps1 ghi vào dia-chi.txt.
//
//go:embed dia-chi.txt
var diaChi string

// Gắn khi dựng: -ldflags "-X main.phienBan=1.0.0"
var phienBan = "chưa phát hành"

func main() {
	if s := os.Getenv("CHAT_SERVER"); s != "" {
		diaChi = s
	}
	os.Exit(chay.Chay(strings.TrimSpace(diaChi), phienBan, os.Args[1:]))
}
