package caidat

import (
	"os"
	"strings"
	"testing"
)

func docPATH(t *testing.T) (p string) {
	t.Helper()
	if _, err := suaPATH(func(s string) string { p = s; return s }); err != nil {
		t.Fatal(err)
	}
	return
}

// Chỉ chạy khi đặt CHAT_THU_PATH=1 vì bài này sửa PATH thật của người dùng (rồi trả lại).
func TestCaiGo(t *testing.T) {
	if os.Getenv("CHAT_THU_PATH") == "" {
		t.Skip("đặt CHAT_THU_PATH=1 để chạy")
	}
	goc := docPATH(t)
	defer suaPATH(func(string) string { return goc })
	dai := `%USERPROFILE%\bin;C:\Có dấu\ộ;` + strings.Repeat(`C:\mot\thu\muc\rat\dai;`, 200) + `D:\cuoi`
	for _, dau := range []string{"", `C:\a`, `C:\a;`, dai} {
		suaPATH(func(string) string { return dau })
		for i := range 2 {
			s, err := Cai()
			if err != nil || strings.Contains(s, "ĐÓNG") != (i == 0) {
				t.Fatal(s, err)
			}
		}
		d, _ := duongDan()
		thuMuc := strings.TrimSuffix(d, `\chat.exe`)
		if p := docPATH(t); !strings.HasPrefix(p, dau) || strings.Count(p, thuMuc) != 1 {
			t.Fatalf("%d ký tự -> %d", len(dau), len(p))
		}
		if _, err := os.Stat(d); err != nil {
			t.Fatal(err)
		}
		if _, err := Go(); err != nil {
			t.Fatal(err)
		}
		if p := docPATH(t); strings.TrimSuffix(p, ";") != strings.TrimSuffix(dau, ";") {
			t.Fatalf("gỡ xong PATH phải như cũ: %q", p[max(0, len(p)-60):])
		}
		if _, err := os.Stat(d); err == nil {
			t.Fatal("chưa xóa app")
		}
	}
}
