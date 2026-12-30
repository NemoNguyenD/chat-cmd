package ketnoi

import (
	"syscall"
	"unsafe"
)

// proxyHeThong đọc proxy cố định trong Settings > Network > Proxy của Windows (không hỗ trợ file PAC).
func proxyHeThong() string {
	duong, _ := syscall.UTF16PtrFromString(`Software\Microsoft\Windows\CurrentVersion\Internet Settings`)
	var k syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, duong, 0, syscall.KEY_READ, &k) != nil {
		return ""
	}
	defer syscall.RegCloseKey(k)
	doc := func(ten string, b []byte) (uint32, bool) {
		t, _ := syscall.UTF16PtrFromString(ten)
		n := uint32(len(b))
		return n, syscall.RegQueryValueEx(k, t, nil, nil, &b[0], &n) == nil
	}
	var bat [4]byte
	if _, ok := doc("ProxyEnable", bat[:]); !ok || bat[0] == 0 {
		return ""
	}
	var gt [1024]uint16
	n, ok := doc("ProxyServer", unsafe.Slice((*byte)(unsafe.Pointer(&gt[0])), len(gt)*2))
	if !ok {
		return ""
	}
	return syscall.UTF16ToString(gt[:n/2])
}
