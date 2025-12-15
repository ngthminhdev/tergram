# 🚀 Quick Setup - Test Telegram Client

## Bước 1: Lấy API Credentials (5 phút)

1. Mở: https://my.telegram.org/apps
2. Đăng nhập bằng số điện thoại Telegram
3. Điền form tạo app:
   - **App title**: Tergram (hoặc tên bất kỳ)
   - **Short name**: tergram
   - **Platform**: Desktop
4. Copy `api_id` và `api_hash`

## Bước 2: Cấu hình (1 phút)

Mở file `cmd/test-telegram/main.go`, tìm 3 dòng này và thay thế:

```go
apiID := 0 // TODO: Thay bằng API ID của bạn
apiHash := "" // TODO: Thay bằng API Hash của bạn  
phone := "" // TODO: Thay bằng số điện thoại của bạn (format: +84...)
```

**Ví dụ:**
```go
apiID := 12345678
apiHash := "abcdef1234567890abcdef1234567890"
phone := "+84987654321"
```

## Bước 3: Build & Run

```bash
# Cách 1: Dùng script
./test-telegram.sh

# Cách 2: Manual
go build -o tmp/test-telegram ./cmd/test-telegram
./tmp/test-telegram
```

## Bước 4: Authenticate

1. Chạy program
2. Telegram sẽ gửi code về app hoặc SMS
3. Nhập code vào terminal
4. Done! ✅

## Bước 5: Test API

Menu options:
- **1**: List tất cả chats (lấy chat ID)
- **2**: Get messages từ một chat
- **3**: Send message tới một chat
- **4**: Exit

---

## ⚡ Quick Test Flow

```
# Chạy program
./tmp/test-telegram

# Nhập code khi được yêu cầu
Enter code from Telegram: 12345

# Chọn 1 - List chats
1
# Sẽ thấy danh sách chat với ID

# Chọn 2 - Get messages
2
Enter chat ID: 123456789
Enter number of messages: 10
# Sẽ thấy 10 tin nhắn gần nhất

# Chọn 3 - Send message
3
Enter chat ID: 123456789
Enter message text: Hello from Tergram!
# Message được gửi!
```

## 📝 Notes

- **Session**: Lưu tại `~/.td/`, lần sau không cần code
- **Clear session**: `rm -rf ~/.td/` nếu muốn auth lại
- **Phone format**: Phải có country code (+84, +1, +44, etc.)

## ❌ Common Errors

**"not authenticated"**
→ Run lại và auth

**"invalid chat ID"**  
→ Check ID từ list chats

**"PHONE_NUMBER_INVALID"**
→ Check phone format: +84123456789

## 🎯 What's Next?

Sau khi test thành công, có thể:
1. Tích hợp vào TUI app chính
2. Thay mock data bằng real data
3. Add real-time message updates

Chi tiết xem: `TELEGRAM_INTEGRATION.md`
