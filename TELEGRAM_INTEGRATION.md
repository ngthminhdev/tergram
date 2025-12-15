# Hướng dẫn tích hợp Telegram API

## Bước 1: Chọn Telegram Library

### Tùy chọn 1: gotd/td (Khuyến nghị)
```bash
go get github.com/gotd/td
```

**Ưu điểm:**
- Pure Go implementation
- Hỗ trợ đầy đủ Telegram Client API
- Performance tốt
- Có typing, live updates

### Tùy chọn 2: go-telegram-bot-api
```bash
go get github.com/go-telegram-bot-api/telegram-bot-api/v5
```

**Ưu điểm:**
- Đơn giản hơn
- Chỉ cần Bot Token (không cần phone number)
- Phù hợp cho bot, không phù hợp cho chat client

## Bước 2: Đăng ký Telegram App

1. Truy cập: https://my.telegram.org/apps
2. Đăng nhập bằng số điện thoại
3. Tạo app mới
4. Lưu lại `api_id` và `api_hash`

## Bước 3: Cấu trúc code với gotd/td

### 3.1 Tạo Telegram Client Service

```go
// internal/telegram/client.go
package telegram

import (
	"context"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
)

type Client struct {
	client *telegram.Client
	api    *tg.Client
}

func NewClient(apiID int, apiHash string) *Client {
	client := telegram.NewClient(apiID, apiHash, telegram.Options{})
	return &Client{
		client: client,
	}
}

func (c *Client) Connect(ctx context.Context) error {
	return c.client.Run(ctx, func(ctx context.Context) error {
		c.api = c.client.API()
		return nil
	})
}

func (c *Client) GetChats(ctx context.Context) ([]domain.Chat, error) {
	dialogs, err := c.api.MessagesGetDialogs(ctx, &tg.MessagesGetDialogsRequest{
		Limit: 100,
	})
	if err != nil {
		return nil, err
	}

	var chats []domain.Chat
	// Parse dialogs và convert sang domain.Chat
	// ...
	return chats, nil
}

func (c *Client) GetMessages(ctx context.Context, chatID string) ([]domain.Message, error) {
	// Implement get messages
	// ...
	return nil, nil
}

func (c *Client) SendMessage(ctx context.Context, chatID, text string) error {
	// Implement send message
	// ...
	return nil
}
```

### 3.2 Update Main App Model

```go
// internal/app/model.go
type Model struct {
	// ... existing fields
	
	telegram *telegram.Client
	ctx      context.Context
}

func New(telegramClient *telegram.Client) Model {
	return Model{
		// ... existing initialization
		telegram: telegramClient,
		ctx:      context.Background(),
	}
}
```

### 3.3 Update Commands để load data từ Telegram

```go
// Load chats command
type chatsLoadedMsg struct {
	chats []domain.Chat
}

func loadChatsCmd(client *telegram.Client) tea.Cmd {
	return func() tea.Msg {
		chats, err := client.GetChats(context.Background())
		if err != nil {
			return errMsg{err}
		}
		return chatsLoadedMsg{chats}
	}
}

// Trong Update():
case chatsLoadedMsg:
	m.chats = chatlist.New(msg.chats)
	return m, nil
```

### 3.4 Update Main.go

```go
// cmd/tui-chat/main.go
package main

import (
	"context"
	"fmt"
	"os"
	"tergram/internal/app"
	"tergram/internal/telegram"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	// Load từ env hoặc config file
	apiID := 12345 // YOUR_API_ID
	apiHash := "your_api_hash"
	
	// Initialize Telegram client
	tgClient := telegram.NewClient(apiID, apiHash)
	
	// Connect to Telegram (có thể cần auth flow)
	if err := tgClient.Connect(context.Background()); err != nil {
		fmt.Println("Failed to connect to Telegram:", err)
		os.Exit(1)
	}
	
	// Initialize TUI app với Telegram client
	p := tea.NewProgram(app.New(tgClient), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}
```

## Bước 4: Authentication Flow

Telegram yêu cầu auth bằng phone number và code:

```go
func (c *Client) Auth(ctx context.Context, phone string) error {
	return c.client.Run(ctx, func(ctx context.Context) error {
		// Send code request
		sentCode, err := c.api.AuthSendCode(ctx, &tg.AuthSendCodeRequest{
			PhoneNumber: phone,
			Settings: tg.CodeSettings{},
		})
		if err != nil {
			return err
		}
		
		// Wait for user to input code (tích hợp vào TUI)
		code := promptForCode() // Implement này trong TUI
		
		// Sign in with code
		auth, err := c.api.AuthSignIn(ctx, &tg.AuthSignInRequest{
			PhoneNumber: phone,
			PhoneCodeHash: sentCode.PhoneCodeHash,
			PhoneCode: code,
		})
		
		return err
	})
}
```

## Bước 5: Real-time Updates

Để nhận tin nhắn real-time:

```go
func (c *Client) ListenUpdates(ctx context.Context) tea.Cmd {
	return func() tea.Msg {
		updates := c.client.Updates()
		// Subscribe to updates
		updates.Handle(func(ctx context.Context, u tg.UpdatesClass) error {
			// Convert update thành message và gửi về TUI
			// return newMessageMsg{...}
		})
		return nil
	}
}
```

## Bước 6: Config Management

Tạo file config:

```go
// internal/config/config.go
package config

type Config struct {
	TelegramAPIID   int    `json:"telegram_api_id"`
	TelegramAPIHash string `json:"telegram_api_hash"`
	SessionFile     string `json:"session_file"`
}

func Load() (*Config, error) {
	// Load từ file hoặc env
}
```

```json
// config.json
{
	"telegram_api_id": 12345,
	"telegram_api_hash": "your_hash_here",
	"session_file": ".telegram_session"
}
```

## Bước 7: Testing Flow

1. **Test với mock data trước** (đã làm)
2. **Tích hợp auth flow** với input component
3. **Load chats thật**
4. **Load messages từ selected chat**
5. **Send message**
6. **Real-time updates**

## Resources

- gotd/td documentation: https://pkg.go.dev/github.com/gotd/td
- Telegram API docs: https://core.telegram.org/api
- gotd examples: https://github.com/gotd/td/tree/main/examples
- Auth flow guide: https://core.telegram.org/api/auth

## Security Notes

- **KHÔNG commit api_id/api_hash vào git**
- Store session securely
- Encrypt config file nếu cần
- Use environment variables hoặc secure vault
