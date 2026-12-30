//go:build !windows

package caidat

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCaiGo(t *testing.T) {
	nha := t.TempDir()
	t.Setenv("HOME", nha)
	t.Setenv("SHELL", "/bin/zsh")
	rc := filepath.Join(nha, ".zshrc")
	os.WriteFile(rc, []byte("alias a=b"), 0o600)
	for i := range 2 { // cài hai lần vẫn chỉ thêm một dòng
		s, err := Cai()
		if err != nil || strings.Contains(s, "ĐÓNG") != (i == 0) {
			t.Fatal(s, err)
		}
	}
	b, _ := os.ReadFile(rc)
	if string(b) != "alias a=b\n"+dongPATH+"\n" {
		t.Fatalf("%q", b)
	}
	f := filepath.Join(nha, ".local/bin/chat")
	if i, err := os.Stat(f); err != nil || i.Mode()&0o111 == 0 {
		t.Fatal(err)
	}
	if _, err := Go(); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(rc)
	i, _ := os.Stat(rc)
	if string(b) != "alias a=b\n" || i.Mode().Perm() != 0o600 {
		t.Fatalf("%q %v", b, i.Mode())
	}
	if _, err := os.Stat(f); err == nil {
		t.Fatal("chưa xóa app")
	}
	if _, err := Go(); err != nil {
		t.Fatal("gỡ lần hai không được lỗi", err)
	}
}
