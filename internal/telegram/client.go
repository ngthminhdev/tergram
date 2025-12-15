package telegram

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"tergram/internal/domain"
	"time"

	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"
)

type Client struct {
	client        *telegram.Client
	api           *tg.Client
	apiID         int
	apiHash       string
	phone         string
	isAuthed      bool
	runCtx        context.Context
	cancel        context.CancelFunc
	peerCache     map[string]tg.InputPeerClass
	cacheTime     time.Time
	messageCache  map[string][]domain.Message
	msgCacheTime  map[string]time.Time
	dispatcher    *tg.UpdateDispatcher
	updateHandler func(domain.Message)
}

func (c *Client) invalidateMessageCache(chatID string) {
	delete(c.messageCache, chatID)
	delete(c.msgCacheTime, chatID)
}

// AuthHandler is used for interactive authentication
type AuthHandler struct {
	PhoneNumber    string
	CodePrompt     func() (string, error)
	PasswordPrompt func() (string, error)
}

func (a AuthHandler) Phone(ctx context.Context) (string, error) {
	return a.PhoneNumber, nil
}

func (a AuthHandler) Password(ctx context.Context) (string, error) {
	if a.PasswordPrompt != nil {
		return a.PasswordPrompt()
	}
	return "", fmt.Errorf("password prompt not set")
}

func (a AuthHandler) Code(ctx context.Context, sentCode *tg.AuthSentCode) (string, error) {
	if a.CodePrompt != nil {
		return a.CodePrompt()
	}
	return "", fmt.Errorf("code prompt not set")
}

func (a AuthHandler) AcceptTermsOfService(ctx context.Context, tos tg.HelpTermsOfService) error {
	return nil
}

func (a AuthHandler) SignUp(ctx context.Context) (auth.UserInfo, error) {
	return auth.UserInfo{}, fmt.Errorf("signup not implemented")
}

func NewClient(apiID int, apiHash string, phone string) *Client {
	return &Client{
		apiID:        apiID,
		apiHash:      apiHash,
		phone:        phone,
		peerCache:    make(map[string]tg.InputPeerClass),
		messageCache: make(map[string][]domain.Message),
		msgCacheTime: make(map[string]time.Time),
	}
}

// SetUpdateHandler sets the callback for receiving new messages
func (c *Client) SetUpdateHandler(handler func(domain.Message)) {
	c.updateHandler = handler
}

// Auth performs authentication flow and keeps client running
func (c *Client) Auth(ctx context.Context, codePrompt func() (string, error), passwordPrompt func() (string, error)) error {
	// Create session storage directory
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("get home dir: %w", err)
	}

	sessionDir := filepath.Join(homeDir, ".tergram")
	if err := os.MkdirAll(sessionDir, 0700); err != nil {
		return fmt.Errorf("create session dir: %w", err)
	}

	sessionPath := filepath.Join(sessionDir, "session.json")
	sessionStorage := &session.FileStorage{
		Path: sessionPath,
	}

	// Create update dispatcher
	dispatcher := tg.NewUpdateDispatcher()
	c.dispatcher = &dispatcher

	c.client = telegram.NewClient(c.apiID, c.apiHash, telegram.Options{
		SessionStorage: sessionStorage,
		UpdateHandler:  c.dispatcher,
	})

	// Create cancellable context for background run
	c.runCtx, c.cancel = context.WithCancel(context.Background())

	// Channel to signal auth completion
	authDone := make(chan error, 1)

	// Run client in background
	go func() {
		err := c.client.Run(c.runCtx, func(ctx context.Context) error {
			c.api = c.client.API()

			// Register update handlers for new messages.
			// Note: channels/supergroups often arrive as UpdateNewChannelMessage.
			c.dispatcher.OnNewMessage(func(ctx context.Context, entities tg.Entities, update *tg.UpdateNewMessage) error {
				msg, ok := update.Message.(*tg.Message)
				if !ok {
					return nil
				}
				c.handleIncomingMessage(entities, msg)
				return nil
			})
			c.dispatcher.OnNewChannelMessage(func(ctx context.Context, entities tg.Entities, update *tg.UpdateNewChannelMessage) error {
				msg, ok := update.Message.(*tg.Message)
				if !ok {
					return nil
				}
				c.handleIncomingMessage(entities, msg)
				return nil
			})

			// Perform auth flow with handler
			authHandler := AuthHandler{
				PhoneNumber:    c.phone,
				CodePrompt:     codePrompt,
				PasswordPrompt: passwordPrompt,
			}

			if err := c.client.Auth().IfNecessary(ctx, auth.NewFlow(
				authHandler,
				auth.SendCodeOptions{},
			)); err != nil {
				authDone <- fmt.Errorf("auth flow: %w", err)
				return err
			}

			c.isAuthed = true
			authDone <- nil
			// Keep running for API calls and updates
			<-ctx.Done()
			return ctx.Err()
		})

		if err != nil && err != context.Canceled {
			// Log error but don't block
			fmt.Printf("Client run error: %v\n", err)
		}
	}()

	// Wait for auth to complete
	select {
	case err := <-authDone:
		if err != nil {
			c.Stop()
			return err
		}
		// Give a moment for API to be ready
		time.Sleep(100 * time.Millisecond)
		return nil
	case <-ctx.Done():
		c.Stop()
		return ctx.Err()
	}
}

// Stop stops the client
func (c *Client) Stop() {
	if c.cancel != nil {
		c.cancel()
	}
}

// IsAuthed returns whether client is authenticated
func (c *Client) IsAuthed() bool {
	return c.isAuthed
}

// GetChats retrieves list of dialogs/chats
func (c *Client) GetChats(ctx context.Context) ([]domain.Chat, error) {
	if !c.isAuthed {
		return nil, fmt.Errorf("not authenticated")
	}

	var allChats []domain.Chat

	dialogs, err := c.api.MessagesGetDialogs(ctx, &tg.MessagesGetDialogsRequest{
		Limit:      10,
		OffsetDate: 0,
		OffsetID:   0,
		OffsetPeer: &tg.InputPeerEmpty{},
	})
	if err != nil {
		return nil, fmt.Errorf("get dialogs: %w", err)
	}

	switch d := dialogs.(type) {
	case *tg.MessagesDialogs:
		allChats = parseDialogs(d.Dialogs, d.Chats, d.Users, d.Messages)
	case *tg.MessagesDialogsSlice:
		allChats = parseDialogs(d.Dialogs, d.Chats, d.Users, d.Messages)
	}

	return allChats, nil
}

// GetMessages retrieves messages from a specific chat with caching
func (c *Client) GetMessages(ctx context.Context, chatID string, limit int) ([]domain.Message, error) {
	if !c.isAuthed {
		return nil, fmt.Errorf("not authenticated")
	}

	if limit <= 0 {
		limit = 100
	}

	// Check cache first (valid for 10 seconds)
	if cached, ok := c.messageCache[chatID]; ok {
		if time.Since(c.msgCacheTime[chatID]) < 10*time.Second {
			return cached, nil
		}
	}

	// Get peer - need to find the dialog to get correct peer type
	peer, err := c.resolvePeer(ctx, chatID)
	if err != nil {
		return nil, fmt.Errorf("resolve peer: %w", err)
	}

	// Get history
	messages, err := c.api.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{
		Peer:  peer,
		Limit: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("get history: %w", err)
	}

	var result []domain.Message

	switch m := messages.(type) {
	case *tg.MessagesMessages:
		result = parseMessages(m.Messages, m.Users, chatID)
	case *tg.MessagesMessagesSlice:
		result = parseMessages(m.Messages, m.Users, chatID)
	case *tg.MessagesChannelMessages:
		result = parseMessages(m.Messages, m.Users, chatID)
	}

	// Reverse to show oldest first
	for i := len(result)/2 - 1; i >= 0; i-- {
		opp := len(result) - 1 - i
		result[i], result[opp] = result[opp], result[i]
	}

	// Cache the result
	c.messageCache[chatID] = result
	c.msgCacheTime[chatID] = time.Now()

	return result, nil
}

// SendMessage sends a text message to a chat
func (c *Client) SendMessage(ctx context.Context, chatID, text string) error {
	if !c.isAuthed {
		return fmt.Errorf("not authenticated")
	}

	// Validate message text
	if text == "" {
		return fmt.Errorf("message text is empty")
	}

	peer, err := c.resolvePeer(ctx, chatID)
	if err != nil {
		return fmt.Errorf("resolve peer: %w", err)
	}

	// Use Messages.SendMessage with all required fields
	_, err = c.api.MessagesSendMessage(ctx, &tg.MessagesSendMessageRequest{
		NoWebpage:  false,
		Silent:     false,
		Background: false,
		ClearDraft: false,
		Peer:       peer,
		Message:    text,
		RandomID:   time.Now().UnixNano(),
	})

	if err != nil {
		return fmt.Errorf("send message: %w", err)
	}

	// Ensure the next history fetch isn't served from cache.
	c.invalidateMessageCache(chatID)

	return nil
}

// MarkAsRead marks messages as read in a chat
func (c *Client) MarkAsRead(ctx context.Context, chatID string) error {
	if !c.isAuthed {
		return fmt.Errorf("not authenticated")
	}

	peer, err := c.resolvePeer(ctx, chatID)
	if err != nil {
		return fmt.Errorf("resolve peer: %w", err)
	}

	// Check if it's a channel
	if channel, ok := peer.(*tg.InputPeerChannel); ok {
		// For channels, use channels.ReadHistory
		_, err = c.api.ChannelsReadHistory(ctx, &tg.ChannelsReadHistoryRequest{
			Channel: &tg.InputChannel{
				ChannelID:  channel.ChannelID,
				AccessHash: channel.AccessHash,
			},
			MaxID: 0, // 0 means mark all as read
		})
	} else {
		// For users and chats, use messages.ReadHistory
		_, err = c.api.MessagesReadHistory(ctx, &tg.MessagesReadHistoryRequest{
			Peer:  peer,
			MaxID: 0, // 0 means mark all as read
		})
	}

	if err != nil {
		return fmt.Errorf("mark as read: %w", err)
	}

	return nil
}

// resolvePeer resolves chat ID to correct InputPeer with caching
func (c *Client) resolvePeer(ctx context.Context, chatID string) (tg.InputPeerClass, error) {
	// Check cache first (valid for 5 minutes)
	if peer, ok := c.peerCache[chatID]; ok && time.Since(c.cacheTime) < 5*time.Minute {
		return peer, nil
	}

	// Get all dialogs to find the correct peer type
	dialogs, err := c.api.MessagesGetDialogs(ctx, &tg.MessagesGetDialogsRequest{
		Limit:      100,
		OffsetDate: 0,
		OffsetID:   0,
		OffsetPeer: &tg.InputPeerEmpty{},
	})
	if err != nil {
		return nil, fmt.Errorf("get dialogs: %w", err)
	}

	var dialogsList []tg.DialogClass
	var chats []tg.ChatClass
	var users []tg.UserClass

	switch d := dialogs.(type) {
	case *tg.MessagesDialogs:
		dialogsList = d.Dialogs
		chats = d.Chats
		users = d.Users
	case *tg.MessagesDialogsSlice:
		dialogsList = d.Dialogs
		chats = d.Chats
		users = d.Users
	}

	// Find matching dialog
	for _, dialog := range dialogsList {
		d, ok := dialog.(*tg.Dialog)
		if !ok {
			continue
		}

		switch peer := d.Peer.(type) {
		case *tg.PeerUser:
			if fmt.Sprintf("user:%d", peer.UserID) == chatID {
				// Find access hash
				for _, user := range users {
					if u, ok := user.(*tg.User); ok && u.ID == peer.UserID {
						inputPeer := &tg.InputPeerUser{
							UserID:     u.ID,
							AccessHash: u.AccessHash,
						}
						// Cache the result
						c.peerCache[chatID] = inputPeer
						c.cacheTime = time.Now()
						return inputPeer, nil
					}
				}
			}
		case *tg.PeerChat:
			if fmt.Sprintf("chat:%d", peer.ChatID) == chatID {
				inputPeer := &tg.InputPeerChat{ChatID: peer.ChatID}
				// Cache the result
				c.peerCache[chatID] = inputPeer
				c.cacheTime = time.Now()
				return inputPeer, nil
			}
		case *tg.PeerChannel:
			if fmt.Sprintf("channel:%d", peer.ChannelID) == chatID {
				// Find access hash
				for _, chat := range chats {
					if ch, ok := chat.(*tg.Channel); ok && ch.ID == peer.ChannelID {
						inputPeer := &tg.InputPeerChannel{
							ChannelID:  ch.ID,
							AccessHash: ch.AccessHash,
						}
						// Cache the result
						c.peerCache[chatID] = inputPeer
						c.cacheTime = time.Now()
						return inputPeer, nil
					}
				}
			}
		}
	}

	return nil, fmt.Errorf("peer not found: %s", chatID)
}

// Helper functions

func parseDialogs(dialogs []tg.DialogClass, chats []tg.ChatClass, users []tg.UserClass, messages []tg.MessageClass) []domain.Chat {
	var result []domain.Chat

	// Create maps for quick lookup
	chatMap := make(map[int64]tg.ChatClass)
	for _, chat := range chats {
		switch c := chat.(type) {
		case *tg.Chat:
			chatMap[c.ID] = c
		case *tg.Channel:
			chatMap[c.ID] = c
		}
	}

	userMap := make(map[int64]tg.UserClass)
	for _, user := range users {
		if u, ok := user.(*tg.User); ok {
			userMap[u.ID] = u
		}
	}

	messageMap := make(map[int]tg.MessageClass)
	for _, msg := range messages {
		if m, ok := msg.(*tg.Message); ok {
			messageMap[m.ID] = m
		}
	}

	for _, dialog := range dialogs {
		d, ok := dialog.(*tg.Dialog)
		if !ok {
			continue
		}

		var chat domain.Chat

		switch peer := d.Peer.(type) {
		case *tg.PeerUser:
			if user, ok := userMap[peer.UserID].(*tg.User); ok {
				chat.ID = fmt.Sprintf("user:%d", user.ID)
				chat.Title = getUserName(*user)
				chat.PeerType = "user"
			}
		case *tg.PeerChat:
			if c, ok := chatMap[peer.ChatID].(*tg.Chat); ok {
				chat.ID = fmt.Sprintf("chat:%d", c.ID)
				chat.Title = c.Title
				chat.PeerType = "chat"
			}
		case *tg.PeerChannel:
			if channel, ok := chatMap[peer.ChannelID].(*tg.Channel); ok {
				chat.ID = fmt.Sprintf("channel:%d", channel.ID)
				chat.Title = channel.Title
				chat.PeerType = "channel"
			}
		}

		// Get last message text
		if msg, ok := messageMap[d.TopMessage].(*tg.Message); ok {
			chat.Last = msg.Message
			if len(chat.Last) > 50 {
				chat.Last = chat.Last[:50] + "..."
			}
		}

		// Get unread count
		chat.UnreadCount = d.UnreadCount

		if chat.ID != "" {
			result = append(result, chat)
		}
	}

	return result
}

func parseMessages(messages []tg.MessageClass, users []tg.UserClass, chatID string) []domain.Message {
	var result []domain.Message

	userMap := make(map[int64]string)
	for _, user := range users {
		if u, ok := user.(*tg.User); ok {
			userMap[u.ID] = getUserName(*u)
		}
	}

	for _, msg := range messages {
		m, ok := msg.(*tg.Message)
		if !ok {
			continue
		}

		message := domain.Message{
			ID:        fmt.Sprintf("%d", m.ID),
			ChatID:    chatID,
			Text:      m.Message,
			Timestamp: time.Unix(int64(m.Date), 0),
			IsMe:      m.Out,
			Unread:    m.Out == false && m.MediaUnread, // Unread if not from me and marked as unread
		}

		// Handle FromID - can be nil for service messages
		if m.Out {
			message.From = "Me"
		} else if m.FromID != nil {
			// Try to get name from FromID
			if peerUser, ok := m.FromID.(*tg.PeerUser); ok {
				if name, exists := userMap[peerUser.UserID]; exists {
					message.From = name
				} else {
					message.From = "Unknown"
				}
			} else {
				message.From = "Unknown"
			}
		} else {
			// Service message or system message
			message.From = "System"
		}

		result = append(result, message)
	}

	return result
}

// getUserName converts tg.User (by value) to name string
func getUserName(user tg.User) string {
	if user.Username != "" {
		return user.Username
	}
	name := user.FirstName
	if user.LastName != "" {
		name += " " + user.LastName
	}
	if name == "" {
		name = fmt.Sprintf("User%d", user.ID)
	}
	return name
}

// getPeerID converts Peer to string ID
func (c *Client) getPeerID(peer tg.PeerClass) string {
	switch p := peer.(type) {
	case *tg.PeerUser:
		return fmt.Sprintf("user:%d", p.UserID)
	case *tg.PeerChat:
		return fmt.Sprintf("chat:%d", p.ChatID)
	case *tg.PeerChannel:
		return fmt.Sprintf("channel:%d", p.ChannelID)
	default:
		return ""
	}
}

func (c *Client) handleIncomingMessage(entities tg.Entities, msg *tg.Message) {
	if msg == nil {
		return
	}

	domainMsg := domain.Message{
		ID:        fmt.Sprintf("%d", msg.ID),
		ChatID:    c.getPeerID(msg.PeerID),
		Text:      msg.Message,
		Timestamp: time.Unix(int64(msg.Date), 0),
		IsMe:      msg.Out,
		Unread:    !msg.Out && msg.MediaUnread,
	}

	if msg.Out {
		domainMsg.From = "Me"
	} else if msg.PostAuthor != "" {
		// Channel posts may not have FromID; Telegram provides PostAuthor string.
		domainMsg.From = msg.PostAuthor
	} else if msg.FromID != nil {
		switch from := msg.FromID.(type) {
		case *tg.PeerUser:
			if user, ok := entities.Users[from.UserID]; ok {
				domainMsg.From = getUserName(*user)
			} else {
				domainMsg.From = "Unknown"
			}
		case *tg.PeerChat:
			if chat, ok := entities.Chats[from.ChatID]; ok {
				domainMsg.From = chat.Title
			} else {
				domainMsg.From = "Unknown"
			}
		case *tg.PeerChannel:
			if ch, ok := entities.Channels[from.ChannelID]; ok {
				domainMsg.From = ch.Title
			} else {
				domainMsg.From = "Unknown"
			}
		default:
			domainMsg.From = "Unknown"
		}
	} else {
		// Service/system messages or channel posts without PostAuthor.
		switch peer := msg.PeerID.(type) {
		case *tg.PeerChannel:
			if ch, ok := entities.Channels[peer.ChannelID]; ok {
				domainMsg.From = ch.Title
			} else {
				domainMsg.From = "Channel"
			}
		case *tg.PeerChat:
			if chat, ok := entities.Chats[peer.ChatID]; ok {
				domainMsg.From = chat.Title
			} else {
				domainMsg.From = "System"
			}
		default:
			domainMsg.From = "System"
		}
	}

	if c.updateHandler != nil {
		c.updateHandler(domainMsg)
	}
}
