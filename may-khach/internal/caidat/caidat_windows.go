package caidat

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var (
	regSetValue        = syscall.NewLazyDLL("advapi32.dll").NewProc("RegSetValueExW")
	sendMessageTimeout = syscall.NewLazyDLL("user32.dll").NewProc("SendMessageTimeoutW")
)

const khongThay = syscall.Errno(2) // ERROR_FILE_NOT_FOUND

func duongDan() (string, error) {
	d := os.Getenv("LOCALAPPDATA")
	if d == "" {
		return "", errors.New("không tìm thấy thư mục LOCALAPPDATA")
	}
	return filepath.Join(d, "chat-cmd", "chat.exe"), nil
}

// suaPATH đọc PATH của người dùng trong registry, sửa rồi ghi lại đúng kiểu dữ liệu cũ.
// Không dùng setx vì setx cắt cụt PATH dài hơn 1024 ký tự.
func suaPATH(sua func(string) string) (bool, error) {
	nhanh, _ := syscall.UTF16PtrFromString("Environment")
	ten, _ := syscall.UTF16PtrFromString("Path")
	var k syscall.Handle
	if err := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, nhanh, 0, syscall.KEY_READ|syscall.KEY_WRITE, &k); err != nil {
		return false, err
	}
	defer syscall.RegCloseKey(k)
	cu, kieu := "", uint32(syscall.REG_EXPAND_SZ)
	var n uint32
	switch err := syscall.RegQueryValueEx(k, ten, nil, &kieu, nil, &n); {
	case err == khongThay:
		kieu = syscall.REG_EXPAND_SZ
	case err != nil:
		return false, err
	case kieu != syscall.REG_SZ && kieu != syscall.REG_EXPAND_SZ:
		return false, errors.New("PATH có kiểu dữ liệu lạ, không dám sửa")
	case n > 0:
		b := make([]uint16, n/2+1)
		n = uint32(len(b) * 2)
		if err := syscall.RegQueryValueEx(k, ten, nil, &kieu, (*byte)(unsafe.Pointer(&b[0])), &n); err != nil {
			return false, err
		}
		cu = syscall.UTF16ToString(b)
	}
	moi := sua(cu)
	if moi == cu {
		return false, nil
	}
	b := append(utf16.Encode([]rune(moi)), 0)
	if r, _, _ := regSetValue.Call(uintptr(k), uintptr(unsafe.Pointer(ten)), 0, uintptr(kieu), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)*2)); r != 0 {
		return false, syscall.Errno(r)
	}
	// Báo cho Explorer biết để cửa sổ cmd mở sau nhận PATH mới
	sendMessageTimeout.Call(0xffff, 0x1a, 0, uintptr(unsafe.Pointer(nhanh)), 2, 2000, 0)
	return true, nil
}

func bo(path, thuMuc string) string {
	var con []string
	for _, x := range strings.Split(path, ";") {
		if !strings.EqualFold(strings.TrimRight(strings.TrimSpace(x), `\`), thuMuc) {
			con = append(con, x)
		}
	}
	return strings.Join(con, ";")
}

func themPATH(thuMuc string) (bool, error) {
	return suaPATH(func(p string) string {
		if bo(p, thuMuc) != p {
			return p // đã có
		}
		if p != "" && !strings.HasSuffix(p, ";") {
			p += ";"
		}
		return p + thuMuc
	})
}

func boPATH(thuMuc string) error {
	_, err := suaPATH(func(p string) string { return bo(p, thuMuc) })
	return err
}

// xoa: Windows không cho xóa file đang chạy nhưng cho đổi chỗ, nên chuyển vào thư mục tạm.
func xoa(dich string) error {
	thuMuc := filepath.Dir(dich)
	for _, f := range []string{dich, dich + ".cu", dich + ".moi"} {
		if err := os.Remove(f); err != nil && !errors.Is(err, os.ErrNotExist) {
			tam := filepath.Join(os.TempDir(), "chat-cmd-da-go.exe")
			os.Remove(tam)
			if err := os.Rename(f, tam); err != nil {
				return err
			}
		}
	}
	os.Remove(thuMuc) // chỉ xóa được khi trống
	return nil
}
