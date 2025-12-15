# Testing Telegram Client

## Bước 1: Lấy API Credentials

1. Truy cập: https://my.telegram.org/apps
2. Đăng nhập bằng số điện thoại Telegram của bạn
3. Tạo một app mới (nếu chưa có)
4. Lưu lại:
   - `api_id` (là một số, VD: 12345678)
   - `api_hash` (là một chuỗi, VD: "abcdef1234567890abcdef1234567890")

## Bước 2: Cấu hình Test Client

Mở file `cmd/test-telegram/main.go` và thay đổi 3 dòng này:

```go
apiID := 0 // TODO: Thay bằng API ID của bạn
apiHash := "" // TODO: Thay bằng API Hash của bạn  
phone := "" // TODO: Thay bằng số điện thoại của bạn (format: +84...)
```

Ví dụ:
```go
apiID := 12345678
apiHash := "abcdef1234567890abcdef1234567890"
phone := "+84123456789"
```

## Bước 3: Chạy Test

### Cách 1: Dùng script

```bash
./test-telegram.sh
```

### Cách 2: Build và run thủ công

```bash
# Build
go build -o tmp/test-telegram ./cmd/test-telegram

# Run
./tmp/test-telegram
```

## Bước 4: Authentication Flow

1. Khi chạy, app sẽ yêu cầu nhập code
2. Telegram sẽ gửi code về app hoặc SMS
3. Nhập code vào terminal
4. Nếu thành công, session sẽ được lưu và lần sau không cần code nữa

## Bước 5: Test các chức năng

Menu sẽ hiển thị:

```
📋 Menu:
1. List chats
2. Get messages from a chat
3. Send message
4. Exit
```

### Test 1: List chats

- Chọn option `1`
- Xem danh sách tất cả các chat của bạn
- Lưu lại chat ID để test tiếp

### Test 2: Get messages

- Chọn option `2`
- Nhập chat ID (từ bước trên)
- Nhập số lượng messages muốn lấy (VD: 20)
- Xem danh sách tin nhắn

### Test 3: Send message

- Chọn option `3`
- Nhập chat ID
- Nhập nội dung tin nhắn
- Message sẽ được gửi đến chat đó

## Output mẫu

```
🚀 Telegram Client Test
========================

🔐 Authenticating...
Enter code from Telegram: 12345
✅ Authenticated successfully!

📋 Menu:
1. List chats
2. Get messages from a chat
3. Send message
4. Exit

Chọn option (1-4): 1

📥 Fetching chats...

✅ Found 15 chats:

1. [ID: 123456789] Alice
   Last: Hey! How are you?
2. [ID: 987654321] Work Group
   Last: Meeting at 3pm
3. [ID: 555555555] Bob
   Last: Thanks!
...
```

## Lưu ý quan trọng

### Session Storage

- Session được lưu trong thư mục home: `~/.td/`
- File session chứa auth token, **GIỮ BÍ MẬT**
- Lần chạy thứ 2 trở đi không cần nhập code nữa

### Chat ID Format

- User chats: ID là user ID (số dương)
- Group chats: ID là chat ID (số dương)
- Channels: ID là channel ID (số dương)
- Lưu ý: Một số API có thể yêu cầu format khác (-100 prefix cho supergroup)

### Errors thường gặp

#### "not authenticated"
- Chạy lại và auth từ đầu
- Xóa session file nếu bị lỗi

#### "invalid chat ID"
- Check lại chat ID có đúng không
- Thử với chat khác

#### "auth failed"
- Check api_id, api_hash có đúng không
- Check phone number có đúng format không (+84...)
- Check code có đúng không

#### "PHONE_NUMBER_INVALID"
- Số điện thoại phải có country code (+84, +1, etc.)
- Số điện thoại phải đã đăng ký Telegram

## Troubleshooting

### Clear session và auth lại

```bash
rm -rf ~/.td/
```

### Enable debug logs

Trong `client.go`, thêm vào Options:

```go
telegram.Options{
    Logger: ... // add logger
}
```

### Test với Telegram Bot thay vì User

Nếu muốn test đơn giản hơn, có thể dùng Bot API:
- Tạo bot qua @BotFather
- Dùng Bot Token thay vì phone auth
- Đơn giản hơn nhưng hạn chế hơn (không list được chat của user)

## Next Steps

Sau khi test thành công:
1. ✅ Tích hợp vào TUI app chính
2. ✅ Thay thế mock data bằng real data
3. ✅ Thêm real-time updates
4. ✅ Handle errors gracefully trong UI
