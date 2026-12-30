package ketnoi

import (
	"net/http"
	"net/url"
	"strings"
)

// proxyCuaMay: ưu tiên biến môi trường HTTPS_PROXY, sau đó tới proxy đã cài trong Windows.
func proxyCuaMay(yc *http.Request) (*url.URL, error) {
	if u, err := http.ProxyFromEnvironment(yc); u != nil || err != nil {
		return u, err
	}
	return docProxy(proxyHeThong())
}

// docProxy hiểu cả "may:cong" lẫn "http=may:cong;https=may:cong".
func docProxy(s string) (*url.URL, error) {
	if strings.Contains(s, "=") {
		chon := ""
		for _, x := range strings.Split(s, ";") {
			if loai, may, _ := strings.Cut(strings.TrimSpace(x), "="); strings.EqualFold(loai, "https") {
				chon = may
			}
		}
		s = chon
	}
	if s = strings.TrimSpace(s); s == "" {
		return nil, nil
	}
	if !strings.Contains(s, "://") {
		s = "http://" + s
	}
	return url.Parse(s)
}
