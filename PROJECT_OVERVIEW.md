# 📦 Project Overview - Tergram

## ✅ Hoàn thành

### 1. **TUI App với Mock Data** ✅
- Vim keybindings (h,j,k,l) hoạt động hoàn hảo
- Focus management giữa panels
- Chat list, messages, input components
- Build: `go build -o tmp/tergram ./cmd/tui-chat`
- Run: `./tmp/tergram`

### 2. **Telegram Client Integration** ✅
- Full implementation với gotd/td
- Authentication flow
- Get chats API
- Get messages API  
- Send message API
- Test CLI: `./tmp/test-telegram`

## 📁 Cấu trúc Project

```
tergram/
├── cmd/
│   ├── tui-chat/          # TUI app chính (mock data)
│   └── test-telegram/     # Test CLI cho Telegram API
├── internal/
│   ├── app/               # Main app logic
│   │   ├── keys.go        # Vim keybindings
│   │   ├── layout.go      # Layout computation
│   │   └── model.go       # App model + focus states
│   ├── data/              
│   │   └── seed.go        # Mock data
│   ├── domain/
│   │   ├── chat.go        # Chat model
│   │   └── message.go     # Message model
│   ├── telegram/          # ⭐ NEW
│   │   └── client.go      # Telegram API client
│   └── ui/
│       ├── components/
│       │   ├── chatlist/  # Chat list component
│       │   ├── messages/  # Messages viewport
│       │   ├── input/     # Input box
│       │   └── statusbar/ # Status bar
│       └── styles.go      # Shared styles
└── docs/
    ├── QUICKSTART.md           # Quick start TUI app
    ├── SETUP_TELEGRAM.md       # ⭐ Setup & test Telegram
    ├── TESTING.md              # Detailed testing guide
    └── TELEGRAM_INTEGRATION.md # Integration guide
```

## 🎯 Để Test Telegram API

### Quick Start (5 phút):

```bash
# 1. Get API credentials tại: https://my.telegram.org/apps
# 2. Edit cmd/test-telegram/main.go với api_id, api_hash, phone
# 3. Run:
./test-telegram.sh
```

Chi tiết xem: **SETUP_TELEGRAM.md**

## 🎮 Để Chạy TUI App (Mock Data)

```bash
# Build
go build -o tmp/tergram ./cmd/tui-chat

# Run
./tmp/tergram
```

**Vim keybindings:**
- `j/k` - Move down/up
- `h/l` - Back/Enter chat
- `i` - Type message
- `g/G` - Top/Bottom
- `q` - Quit

Chi tiết xem: **QUICKSTART.md**

## 🔌 Bước Tiếp Theo: Tích hợp Real Data

Để thay mock data bằng Telegram thật:

### Option 1: Quick Integration
Update `cmd/tui-chat/main.go`:
```go
// Instead of:
app.New()

// Use:
tgClient := telegram.NewClient(apiID, apiHash, phone)
tgClient.Auth(ctx, codePrompt)
app.NewWithTelegram(tgClient)
```

### Option 2: Full Refactor
1. Add telegram client vào app Model
2. Replace `data.SeedChats()` → `client.GetChats()`
3. Replace `data.SeedMessages()` → `client.GetMessages()`
4. Update send message handler
5. Add real-time updates

Chi tiết xem: **TELEGRAM_INTEGRATION.md**

## 📚 Documentation

| File | Mục đích |
|------|----------|
| `README.md` | Overview và roadmap |
| `QUICKSTART.md` | Quick start TUI app |
| `SETUP_TELEGRAM.md` | ⭐ Setup & test Telegram (BẮT ĐẦU TỪ ĐÂY) |
| `TESTING.md` | Detailed testing guide |
| `TELEGRAM_INTEGRATION.md` | Integration vào TUI app |

## 🛠️ Development Commands

```bash
# Build TUI app
go build -o tmp/tergram ./cmd/tui-chat

# Build test client
go build -o tmp/test-telegram ./cmd/test-telegram

# Run TUI (mock data)
./tmp/tergram

# Run test client (real Telegram)
./tmp/test-telegram

# Clean
rm -rf tmp/

# Clear Telegram session
rm -rf ~/.td/
```

## 🎨 Features Implemented

### TUI App
- ✅ Vim keybindings (h,j,k,l)
- ✅ Focus management
- ✅ Chat list với cuộn mượt
- ✅ Messages viewport
- ✅ Input box
- ✅ Status bar với hints
- ✅ Responsive layout

### Telegram Client
- ✅ Authentication flow
- ✅ Get chats (dialogs)
- ✅ Get messages (history)
- ✅ Send message
- ✅ Parse users, chats, channels
- ✅ Session storage
- ⬜ Real-time updates (TODO)
- ⬜ Media support (TODO)

## 🚀 Next Steps

1. **Test Telegram API** (5 phút)
   - Follow `SETUP_TELEGRAM.md`
   - Run `./test-telegram.sh`
   
2. **Tích hợp vào TUI** (30 phút)
   - Follow `TELEGRAM_INTEGRATION.md`
   - Replace mock data với real data
   
3. **Polish & Features** (optional)
   - Real-time message updates
   - Search functionality
   - Media support
   - Multiple accounts

## 💡 Tips

- **Session**: Telegram session được lưu tại `~/.td/`, lần sau không cần auth
- **Errors**: Xem `TESTING.md` troubleshooting section
- **API Docs**: https://core.telegram.org/api
- **gotd/td**: https://github.com/gotd/td

## ⚠️ Security

- ❌ **KHÔNG** commit `api_id`, `api_hash` vào git
- ❌ **KHÔNG** share session files
- ✅ Dùng `.gitignore` (đã setup)
- ✅ Dùng env variables hoặc config file

---

**Made with ❤️ using:**
- [Bubbletea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [gotd/td](https://github.com/gotd/td) - Telegram client
- Vim philosophy 🚀
