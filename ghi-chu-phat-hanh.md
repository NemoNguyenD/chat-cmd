Chat ngay trong cửa sổ lệnh. Tin được mã hóa trên máy người gửi, chỉ người trong phòng đọc được.

**Windows** (cmd hoặc PowerShell):

```
curl.exe -fL -o chat.exe https://github.com/NemoNguyenD/chat-cmd/releases/latest/download/chat-windows.exe
.\chat.exe cai-dat
```

**Mac** (Terminal):

```
curl -fL -o chat https://github.com/NemoNguyenD/chat-cmd/releases/latest/download/chat-mac-$(uname -m)
chmod +x chat && ./chat cai-dat
```

Mở cửa sổ mới rồi gõ `chat moi` để tạo phòng.

App chưa có chữ ký số nên máy có thể cảnh báo. Máy công ty: hỏi IT trước khi dùng.
