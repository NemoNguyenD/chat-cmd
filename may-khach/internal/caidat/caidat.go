// Package caidat: chép app vào thư mục riêng của người dùng để gõ `chat` ở đâu cũng được. Không cần quyền admin.
package caidat

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Cai chép app đang chạy vào thư mục riêng và thêm thư mục đó vào PATH của người dùng.
func Cai() (string, error) {
	tu, err := os.Executable()
	if err != nil {
		return "", err
	}
	dich, err := duongDan()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(dich), 0o755); err != nil {
		return "", err
	}
	if !cungFile(tu, dich) {
		if err := thay(tu, dich); err != nil {
			return "", fmt.Errorf("không chép được vào %s: %w", dich, err)
		}
	}
	them, err := themPATH(filepath.Dir(dich))
	if err != nil {
		return "", fmt.Errorf("đã chép vào %s nhưng chưa thêm được vào PATH: %w", dich, err)
	}
	if them {
		return "Đã cài vào " + dich + ".\nHãy ĐÓNG cửa sổ này, mở cửa sổ mới rồi gõ: chat moi", nil
	}
	return "Đã cập nhật " + dich + ". Gõ: chat moi", nil
}

// Go gỡ những gì Cai đã làm.
func Go() (string, error) {
	dich, err := duongDan()
	if err != nil {
		return "", err
	}
	if err := boPATH(filepath.Dir(dich)); err != nil {
		return "", fmt.Errorf("chưa gỡ được khỏi PATH: %w", err)
	}
	if err := xoa(dich); err != nil {
		return "", err
	}
	return "Đã gỡ lệnh chat.", nil
}

func cungFile(a, b string) bool {
	x, e1 := os.Stat(a)
	y, e2 := os.Stat(b)
	return e1 == nil && e2 == nil && os.SameFile(x, y)
}

// thay ghi ra file tạm rồi mới đổi tên, để không bao giờ để lại file cụt.
func thay(tu, dich string) error {
	r, err := os.Open(tu)
	if err != nil {
		return err
	}
	defer r.Close()
	tam := dich + ".moi"
	w, err := os.OpenFile(tam, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, r)
	if e := w.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = os.Rename(tam, dich)
		if err != nil { // Windows: bản cũ đang chạy thì không ghi đè được, nhưng đổi tên được
			cu := dich + ".cu"
			os.Remove(cu)
			if err = os.Rename(dich, cu); err == nil {
				if err = os.Rename(tam, dich); err != nil {
					os.Rename(cu, dich)
				}
			}
		}
	}
	if err != nil {
		os.Remove(tam)
	}
	return err
}
