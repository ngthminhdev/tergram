# Tergram - Terminal Telegram TUI

Ứng dụng Telegram Terminal UI với vim keybindings.

## Tính năng

- ✨ Vim keybindings (h, j, k, l) để điều hướng
- 💬 Hiển thị danh sách chat và tin nhắn
- ⌨️  Input box để gửi tin nhắn
- 🎨 Giao diện TUI đẹp mắt với Bubbletea & Lipgloss
- 🔄 Focus switching giữa các panel

## Cài đặt

```bash
go build -o tmp/tergram ./cmd/tui-chat
```

## Chạy ứng dụng

```bash
./tmp/tergram
```

## Phím tắt

### Điều hướng (Vim-style)
- `j` / `↓` - Di chuyển xuống
- `k` / `↑` - Di chuyển lên
- `h` / `←` - Quay lại chat list
- `l` / `→` - Vào chat đã chọn

### Cuộn trong Messages
- `j` / `k` - Cuộn từng dòng
- `u` / `ctrl+u` - Cuộn nửa trang lên
- `d` / `ctrl+d` - Cuộn nửa trang xuống
- `g` - Đến đầu
- `G` - Đến cuối

### Focus Switching
- `1` / `ctrl+h` - Focus vào Chat List
- `2` / `ctrl+l` - Focus vào Messages
- `i` / `enter` - Focus vào Input (typing mode)

### Trong Input Mode
- `esc` - Thoát input mode
- `enter` - Gửi tin nhắn

### Chung
- `q` / `ctrl+c` - Thoát ứng dụng

## Cấu trúc dự án

```
tergram/
├── cmd/
│   └── tui-chat/
│       └── main.go              # Entry point
├── internal/
│   ├── app/
│   │   ├── model.go             # Main app model
│   │   ├── keys.go              # Key bindings
│   │   └── layout.go            # Layout computation
│   ├── domain/
│   │   ├── chat.go              # Chat domain model
│   │   └── message.go           # Message domain model
│   ├── data/
│   │   └── seed.go              # Seed data cho demo
│   └── ui/
│       ├── styles.go            # Shared styles
│       └── components/
│           ├── chatlist/        # Chat list component
│           ├── messages/        # Messages viewport component
│           ├── input/           # Input box component
│           └── statusbar/       # Status bar component
└── tmp/
    └── tergram                  # Compiled binary
```

## TODO (Tích hợp Telegram thật)

- [ ] Tích hợp Telegram Client API (gotd/td hoặc go-telegram-bot-api)
- [ ] Authentication với Telegram
- [ ] Load chats thật từ Telegram
- [ ] Gửi/nhận tin nhắn real-time
- [ ] Hỗ trợ media (ảnh, video, file)
- [ ] Search chats
- [ ] Notifications

## Dependencies

- [Bubbletea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Bubbles](https://github.com/charmbracelet/bubbles) - TUI components
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Styling

## License

MIT
