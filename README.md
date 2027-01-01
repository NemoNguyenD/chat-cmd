# chat-cmd

Chat với bạn bè ngay trong cửa sổ lệnh của Windows và Mac. Tin được mã hóa trên máy người gửi và chỉ giải mã trên máy người nhận; server chỉ chuyển dữ liệu đã mã hóa và không lưu gì.

## Cài

**Windows 10 trở lên** (cmd hoặc PowerShell):

```
curl.exe -fL -o chat.exe https://github.com/NemoNguyenD/chat-cmd/releases/latest/download/chat-windows.exe
.\chat.exe cai-dat
```

**macOS 13 trở lên** (Terminal):

```
curl -fL -o chat https://github.com/NemoNguyenD/chat-cmd/releases/latest/download/chat-mac-$(uname -m)
chmod +x chat && ./chat cai-dat
```

Mở cửa sổ mới rồi dùng. Gỡ: `chat go-bo`.

## Dùng

| Lệnh | Tác dụng |
|---|---|
| `chat moi` | Tạo phòng mới, nhận mã phòng và mật khẩu để gửi cho bạn bè |
| `chat <mã phòng>` | Vào phòng, app hỏi mật khẩu |

Mỗi người có một mật danh ngẫu nhiên. Trong phòng gõ `/giup` để xem các lệnh. Tối đa 10 người một phòng, chỉ gửi chữ, không lưu lịch sử.
| Phòng cộng đồng | Thông tin |
|---|---|
| Lệnh | `chat phong-by6wa5` |
| Mật khẩu | `dnbt-90hy-g346-dv8w` |

## Bảo mật

- Mật khẩu phòng 80 bit do app sinh; PBKDF2-SHA256 + HKDF; trao đổi khóa X25519 cho từng cặp máy; mỗi tin một khóa AES-256-GCM riêng.
- Server thấy: địa chỉ IP, giờ gửi, độ dài gần đúng, số người trong phòng. Không thấy: nội dung, mật danh, mã phòng, mật khẩu.
- Không chống được: người có mật khẩu đang ở trong phòng, máy bị nhiễm mã độc, hoặc người trong phòng cấu kết với người giữ server để giả danh người khác.
- Thuật toán lấy từ thư viện chuẩn của Go, nhưng giao thức là tự ghép và **chưa có bên thứ ba kiểm định**. Đừng dùng cho việc sống còn.

## Tự dựng server riêng

1. `dua-server-len.ps1` (cần Node.js 22.19+): đưa `may-chu/` lên Cloudflare Workers, ghi địa chỉ vào `may-khach/dia-chi.txt`.
2. `bash dung.sh 1.0.0` (cần Go 1.27): dựng file cho Windows và Mac vào `ban-cai/`.

Kiểm thử: `cd may-chu && npm ci && npm test`, sau đó `cd may-khach && go test ./...`.
