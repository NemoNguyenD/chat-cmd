//go:build !windows

package caidat

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const dongPATH = `export PATH="$HOME/.local/bin:$PATH" # chat-cmd`

func duongDan() (string, error) {
	d, err := os.UserHomeDir()
	return filepath.Join(d, ".local", "bin", "chat"), err
}

// fileCauHinh: file mà cửa sổ Terminal mới sẽ đọc.
func fileCauHinh() (string, error) {
	d, err := os.UserHomeDir()
	ten := ".zshrc" // mặc định trên Mac
	if strings.HasSuffix(os.Getenv("SHELL"), "bash") {
		ten = ".bash_profile"
	}
	return filepath.Join(d, ten), err
}

func themPATH(string) (bool, error) {
	f, err := fileCauHinh()
	if err != nil {
		return false, err
	}
	b, err := os.ReadFile(f)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	if strings.Contains(string(b), dongPATH) {
		return false, nil
	}
	// Luôn thêm vào ĐẦU PATH: một số Mac có sẵn lệnh `chat` khác (của ppp) trong /usr/sbin
	w, err := os.OpenFile(f, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return false, err
	}
	s := dongPATH + "\n"
	if len(b) > 0 && b[len(b)-1] != '\n' {
		s = "\n" + s
	}
	_, err = w.WriteString(s)
	if e := w.Close(); err == nil {
		err = e
	}
	return true, err
}

func boPATH(string) error {
	f, err := fileCauHinh()
	if err != nil {
		return err
	}
	b, err := os.ReadFile(f)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	moi := strings.Replace(string(b), dongPATH+"\n", "", 1)
	if moi == string(b) {
		return nil
	}
	w, err := os.OpenFile(f, os.O_WRONLY|os.O_TRUNC, 0) // ghi tại chỗ để giữ quyền và liên kết của file
	if err != nil {
		return err
	}
	_, err = w.WriteString(moi)
	if e := w.Close(); err == nil {
		err = e
	}
	return err
}

func xoa(dich string) error {
	if err := os.Remove(dich); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
