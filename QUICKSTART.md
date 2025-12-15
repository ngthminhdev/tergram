# Quick Start Guide

## 🚀 Chạy ngay (với mock data)

```bash
# Build
go build -o tmp/tergram ./cmd/tui-chat

# Chạy
./tmp/tergram
```

## 🎮 Cách sử dụng

### 1. Điều hướng Chat List (Panel trái)
- Nhấn `j` hoặc `↓` để đi xuống
- Nhấn `k` hoặc `↑` để đi lên
- Nhấn `Enter` hoặc `l` để mở chat

### 2. Xem Messages (Panel phải)
- Dùng `j`/`k` để cuộn tin nhắn
- Nhấn `h` để quay lại chat list
- Nhấn `i` để bắt đầu gõ tin nhắn

### 3. Gửi tin nhắn
- Nhấn `i` ở panel messages
- Gõ tin nhắn
- Nhấn `Enter` để gửi
- Nhấn `Esc` để hủy

### 4. Shortcuts hữu ích
- `1` hoặc `Ctrl+h` - Focus chat list
- `2` hoặc `Ctrl+l` - Focus messages
- `g` - Đến đầu tin nhắn
- `G` - Đến cuối tin nhắn
- `Ctrl+u` - Cuộn nửa trang lên
- `Ctrl+d` - Cuộn nửa trang xuống
- `q` hoặc `Ctrl+c` - Thoát

## 📊 Demo Data

App hiện tại dùng mock data với 4 chat:
- Alice - "Hey! How are you?"
- Bob - "Did you see the match yesterday?"
- Team - "Team meeting tomorrow at 9am"
- Random - "Check this out 🤣"

Mỗi chat có vài tin nhắn mẫu để test.

## 🔌 Tích hợp Telegram thật

Xem file [TELEGRAM_INTEGRATION.md](./TELEGRAM_INTEGRATION.md) để biết chi tiết cách:
1. Đăng ký Telegram App (api_id, api_hash)
2. Tích hợp gotd/td library
3. Authentication flow
4. Load chats và messages thật
5. Gửi/nhận tin nhắn real-time

## 🛠️ Development

### Cấu trúc Components

```
internal/ui/components/
├── chatlist/    # Danh sách chat (bubbles/list)
├── messages/    # Tin nhắn với scrolling (bubbles/viewport)
├── input/       # Input box (bubbles/textinput)
└── statusbar/   # Status bar với hints
```

### Thêm tính năng mới

Để thêm tính năng:
1. Thêm domain model trong `internal/domain/`
2. Tạo component trong `internal/ui/components/`
3. Integrate vào `internal/app/model.go`
4. Update key bindings trong `internal/app/keys.go`

## 💡 Tips

- Resize terminal để thấy layout thay đổi
- Thử các vim bindings (hjkl) - tất cả đều work!
- Status bar ở dưới luôn hiển thị hints
- Panel đang focus sẽ có border màu xanh lá

## 🐛 Troubleshooting

### Lỗi "go: module not found"
```bash
go mod tidy
go mod download
```

### UI bị vỡ
- Resize terminal lớn hơn (tối thiểu 80x24)
- Check terminal hỗ trợ colors: `echo $TERM`

### Dependencies lỗi
```bash
go get github.com/charmbracelet/bubbletea
go get github.com/charmbracelet/bubbles
go get github.com/charmbracelet/lipgloss
```

## 🎯 Roadmap

- [ ] Tích hợp Telegram API
- [ ] Authentication UI
- [ ] Search functionality
- [ ] Media support (images, files)
- [ ] Notifications
- [ ] Multiple account support
- [ ] Config file support
- [ ] Theme customization

---

Made with ❤️ using [Bubbletea](https://github.com/charmbracelet/bubbletea)
