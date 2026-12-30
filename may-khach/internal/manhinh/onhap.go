package manhinh

import "unicode"

// ONhap: dòng đang gõ. Giữ nguyên từng ký tự như bộ gõ gửi tới và mỗi lần xóa lùi bỏ đúng một ký tự,
// vì Unikey sửa dấu bằng cách gửi N lần xóa lùi rồi gõ lại; ghép dấu chỉ làm khi hiện.
type ONhap struct {
	chu []rune
	tro int
}

const toiDaNhap = 4000

func (o *ONhap) Chu() string { return GhepDau(string(o.chu)) }
func (o *ONhap) Trong() bool { return len(o.chu) == 0 }
func (o *ONhap) XoaHet()     { o.chu, o.tro = nil, 0 }

func (o *ONhap) Dat(s string) { o.chu = []rune(s); o.tro = len(o.chu) }

func (o *ONhap) Chen(r rune) {
	if unicode.IsControl(r) || len(o.chu) >= toiDaNhap {
		return
	}
	o.chu = append(o.chu, 0)
	copy(o.chu[o.tro+1:], o.chu[o.tro:])
	o.chu[o.tro] = r
	o.tro++
}

func (o *ONhap) XoaLui() {
	if o.tro > 0 {
		o.tro--
		o.chu = append(o.chu[:o.tro], o.chu[o.tro+1:]...)
	}
}

func (o *ONhap) Xoa() {
	if o.tro < len(o.chu) {
		o.chu = append(o.chu[:o.tro], o.chu[o.tro+1:]...)
	}
	for o.tro < len(o.chu) && RongKyTu(o.chu[o.tro]) == 0 {
		o.chu = append(o.chu[:o.tro], o.chu[o.tro+1:]...)
	}
}

func (o *ONhap) XoaTu() {
	for o.tro > 0 && o.chu[o.tro-1] == ' ' {
		o.XoaLui()
	}
	for o.tro > 0 && o.chu[o.tro-1] != ' ' {
		o.XoaLui()
	}
}

func (o *ONhap) Trai() {
	for o.tro > 0 {
		if o.tro--; RongKyTu(o.chu[o.tro]) > 0 {
			return
		}
	}
}

func (o *ONhap) Phai() {
	for o.tro < len(o.chu) {
		if o.tro++; o.tro == len(o.chu) || RongKyTu(o.chu[o.tro]) > 0 {
			return
		}
	}
}

func (o *ONhap) Dau()  { o.tro = 0 }
func (o *ONhap) Cuoi() { o.tro = len(o.chu) }

// Dong chia ô nhập thành các dòng rộng n ô (ngắt đúng chỗ đầy), kèm vị trí con trỏ.
func (o *ONhap) Dong(n int) (ds []string, hang, cot int) {
	n = max(n, 2)
	truoc := len([]rune(GhepDau(string(o.chu[:o.tro]))))
	dong, w := "", 0
	hang, cot = -1, 0
	i := 0
	for _, r := range GhepDau(string(o.chu)) {
		rw := RongKyTu(r)
		if w+rw > n {
			ds = append(ds, dong)
			dong, w = "", 0
		}
		if i == truoc {
			hang, cot = len(ds), w
		}
		dong += string(r)
		w += rw
		i++
	}
	if hang < 0 {
		if w >= n {
			ds = append(ds, dong)
			dong, w = "", 0
		}
		hang, cot = len(ds), w
	}
	return append(ds, dong), hang, cot
}
