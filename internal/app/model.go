package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"tergram/internal/domain"
	"tergram/internal/telegram"
	styles "tergram/internal/ui"
	"tergram/internal/ui/components/chatlist"
	"tergram/internal/ui/components/input"
	"tergram/internal/ui/components/messages"
	"tergram/internal/ui/components/statusbar"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Pre-computed styles to avoid allocations in View()
var (
	overlayStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(2, 4).
			Width(60).
			Align(lipgloss.Center)

	titleTextStyle = lipgloss.NewStyle().
			Bold(true)
)

type focusArea int

const (
	focusChatList focusArea = iota
	focusMessages
	focusInput
)

type authState int

const (
	authStateInit authState = iota
	authStateWaitingCode
	authStateWaitingPassword
	authStateReady
	authStateError
	authStateConfirmDelete
)

type Model struct {
	width, height int

	layout        Layout
	keys          KeyMap
	focus         focusArea
	chats         chatlist.Model
	messages      messages.Model
	input         input.Model
	statusBar     statusbar.Model
	tgClient      *telegram.Client
	authState     authState
	authError     error
	codeInput     string
	passwordInput string
	codeChan      chan string
	passwordChan  chan string
	ctx           context.Context
	chatsData     []domain.Chat
	currentChatID string
	lastLoadTime  time.Time
	lastSendTime  time.Time
	send          func(tea.Msg)

	isMock       bool
	mockMessages map[string][]domain.Message
}

// Message types for async operations
type AuthSuccessMsg struct{}
type AuthCodeNeededMsg struct{}
type AuthPasswordNeededMsg struct{}
type AuthErrorMsg struct{ Err error }
type ChatsLoadedMsg struct{ Chats []domain.Chat }
type MessagesLoadedMsg struct {
	Messages       []domain.Message
	ScrollToBottom bool
}
type MessageSentMsg struct{}
type ErrorMsg struct{ Err error }
type RefreshChatsMsg struct{}
type RefreshMessagesMsg struct{}
type NewMessageMsg struct{ Message domain.Message }

func NewMockModel() Model {
	mockChats, mockMessages := newMockData()

	defaultChatID := "3"
	defaultChatName := "Tech Group"

	m := Model{
		keys:          DefaultKeyMap(),
		focus:         focusChatList,
		chats:         chatlist.New(mockChats),
		messages:      messages.New(),
		input:         input.New(),
		statusBar:     statusbar.New(),
		authState:     authStateReady,
		chatsData:     mockChats,
		mockMessages:  mockMessages,
		currentChatID: defaultChatID,
		isMock:        true,
	}

	// Set up messages view
	m.loadMockMessages(defaultChatID)
	m.statusBar.SetChat(defaultChatName)
	m.statusBar.SetFocus(statusbar.FocusMessages)

	return m
}

func NewWithTelegram(apiID int, apiHash, phone string, send func(tea.Msg)) Model {
	tgClient := telegram.NewClient(apiID, apiHash, phone)

	m := Model{
		keys:         DefaultKeyMap(),
		focus:        focusChatList,
		chats:        chatlist.New([]domain.Chat{}),
		messages:     messages.New(),
		input:        input.New(),
		statusBar:    statusbar.New(),
		tgClient:     tgClient,
		authState:    authStateInit,
		ctx:          context.Background(),
		codeChan:     make(chan string, 1),
		passwordChan: make(chan string, 1),
		send:         send,
	}

	// Set up update handler for incoming messages
	// Use `send` directly (not m.send) because m is passed by value
	tgClient.SetUpdateHandler(func(msg domain.Message) {
		if send != nil {
			send(NewMessageMsg{Message: msg})
		}
	})

	return m
}

func (m Model) Init() tea.Cmd {
	// Skip auth for mock mode
	if m.tgClient == nil {
		return nil
	}

	return func() tea.Msg {
		// Run auth in goroutine with message passing
		go func() {
			// If there's no saved session yet, show code prompt UI early.
			// This avoids looking "stuck" while Telegram is sending the code.
			if m.send != nil {
				if homeDir, err := os.UserHomeDir(); err == nil {
					sessionPath := filepath.Join(homeDir, ".tergram", "session.json")
					if _, err := os.Stat(sessionPath); err != nil && os.IsNotExist(err) {
						m.send(AuthCodeNeededMsg{})
					}
				}
			}

			err := m.tgClient.Auth(m.ctx,
				// Code prompt
				func() (string, error) {
					// Signal UI that code is needed (only if no session)
					if m.send != nil {
						m.send(AuthCodeNeededMsg{})
					}

					// Wait for code from channel
					code, ok := <-m.codeChan
					if !ok {
						return "", fmt.Errorf("code channel closed")
					}
					return code, nil
				},
				// Password prompt (for 2FA)
				func() (string, error) {
					// Signal UI that password is needed
					if m.send != nil {
						m.send(AuthPasswordNeededMsg{})
					}

					// Wait for password from channel
					password, ok := <-m.passwordChan
					if !ok {
						return "", fmt.Errorf("password channel closed")
					}
					return password, nil
				},
			)

			if err != nil {
				if m.send != nil {
					m.send(AuthErrorMsg{Err: err})
				}
				return
			}

			if m.send != nil {
				m.send(AuthSuccessMsg{})
			}
		}()

		// Return nil immediately - messages will come via program.Send()
		return nil
	}
}

// loadChats fetches chat list from Telegram
func (m *Model) loadChats() tea.Msg {
	if m.tgClient == nil {
		return nil
	}
	chats, err := m.tgClient.GetChats(m.ctx)
	if err != nil {
		return ErrorMsg{Err: fmt.Errorf("load chats: %w", err)}
	}
	// Limit to 20 chats
	// if len(chats) > 20 {
	// 	chats = chats[:20]
	// }
	return ChatsLoadedMsg{Chats: chats}
}

// tickRefreshChats creates a 30s ticker for auto-refresh
func tickRefreshChats() tea.Cmd {
	return tea.Tick(30*time.Second, func(t time.Time) tea.Msg {
		return RefreshChatsMsg{}
	})
}

// tickRefreshMessages creates a 15s ticker for auto-refresh current chat
func tickRefreshMessages() tea.Cmd {
	return tea.Tick(15*time.Second, func(t time.Time) tea.Msg {
		return RefreshMessagesMsg{}
	})
}

// loadMessages fetches messages for a chat with rate limiting
func (m *Model) loadMessages(chatID string) tea.Cmd {
	return func() tea.Msg {
		if m.tgClient == nil {
			return nil
		}
		// Rate limit: at least 2s between calls (Premium account)
		if time.Since(m.lastLoadTime) < 2*time.Second {
			return nil
		}
		m.lastLoadTime = time.Now()

		msgs, err := m.tgClient.GetMessages(m.ctx, chatID, 100)
		if err != nil {
			return ErrorMsg{Err: fmt.Errorf("load messages: %w", err)}
		}
		return MessagesLoadedMsg{Messages: msgs}
	}
}

func (m *Model) loadMessagesAfterSend(chatID string) tea.Cmd {
	return func() tea.Msg {
		if m.tgClient == nil {
			return nil
		}
		msgs, err := m.tgClient.GetMessages(m.ctx, chatID, 100)
		if err != nil {
			return ErrorMsg{Err: fmt.Errorf("load messages: %w", err)}
		}
		return MessagesLoadedMsg{Messages: msgs, ScrollToBottom: true}
	}
}

func (m *Model) loadMockMessages(chatID string) {
	if m.mockMessages == nil {
		return
	}

	chatTitle := m.lookupChatTitle(chatID)
	m.messages.SetChat(chatID, chatTitle, m.mockMessages[chatID])
	m.statusBar.SetChat(chatTitle)
	m.statusBar.SetStatus("Mock data loaded")
}

// sendMessage sends a message to current chat
func (m *Model) sendMessage(text string) tea.Cmd {
	return func() tea.Msg {
		if m.tgClient == nil {
			return MessageSentMsg{}
		}
		m.lastSendTime = time.Now()
		err := m.tgClient.SendMessage(m.ctx, m.currentChatID, text)
		if err != nil {
			return ErrorMsg{Err: fmt.Errorf("send message: %w", err)}
		}
		return MessageSentMsg{}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case AuthCodeNeededMsg:
		m.authState = authStateWaitingCode
		m.statusBar.SetStatus("Enter auth code:")
		return m, nil

	case AuthPasswordNeededMsg:
		m.authState = authStateWaitingPassword
		m.statusBar.SetStatus("Enter 2FA password:")
		return m, nil

	case AuthSuccessMsg:
		m.authState = authStateReady
		m.statusBar.SetStatus("Loading chats...")
		return m, m.loadChats

	case AuthErrorMsg:
		m.authState = authStateError
		m.authError = msg.Err

		// Parse FLOOD_WAIT error
		errMsg := msg.Err.Error()
		if strings.Contains(errMsg, "FLOOD_WAIT") {
			// Extract seconds from error message
			parts := strings.Split(errMsg, "(")
			if len(parts) > 1 {
				secondsStr := strings.TrimSuffix(parts[len(parts)-1], ")")
				if seconds, err := strconv.Atoi(secondsStr); err == nil {
					hours := seconds / 3600
					minutes := (seconds % 3600) / 60
					m.authError = fmt.Errorf("FLOOD_WAIT: Please wait %dh %dm before trying again", hours, minutes)
				}
			}
		}

		m.statusBar.SetStatus(fmt.Sprintf("Auth error: %v", m.authError))
		return m, nil

	case ChatsLoadedMsg:
		m.chatsData = msg.Chats

		// Initialize or update chat list
		if m.chats.IsEmpty() {
			m.chats = chatlist.New(msg.Chats)
			if m.layout.LeftW > 0 {
				leftContentW := m.layout.LeftW - 2
				if leftContentW < 1 {
					leftContentW = 1
				}
				m.chats.SetSize(leftContentW, m.layout.ContentH-2)
			}
		} else {
			m.chats.SetChats(msg.Chats)
		}

		m.statusBar.SetStatus(fmt.Sprintf("Loaded %d chats", len(msg.Chats)))

		// Start auto-refresh timer on first load
		cmds = append(cmds, tickRefreshChats())

		// Auto-select first chat (only on initial load)
		if m.currentChatID == "" && len(msg.Chats) > 0 {
			m.currentChatID = msg.Chats[0].ID
			cmds = append(cmds, m.loadMessages(m.currentChatID))
		}
		return m, tea.Batch(cmds...)

	case RefreshChatsMsg:
		// Silently refresh chats in background
		return m, tea.Batch(m.loadChats, tickRefreshChats())

	case MessagesLoadedMsg:
		chatTitle := ""
		for _, c := range m.chatsData {
			if c.ID == m.currentChatID {
				chatTitle = c.Title
				break
			}
		}

		// Check if this is initial load or refresh
		if m.messages.ChatID() == "" || m.messages.ChatID() != m.currentChatID {
			// Initial load - set chat and scroll to bottom
			m.messages.SetChat(m.currentChatID, chatTitle, msg.Messages)
		} else {
			// Refresh - update without changing scroll position
			m.messages.UpdateMessages(msg.Messages)
		}
		if msg.ScrollToBottom {
			m.messages.ScrollToBottom()
		}

		m.statusBar.SetChat(chatTitle)
		m.statusBar.SetStatus("")

		// Start auto-refresh messages for current chat
		return m, tickRefreshMessages()

	case RefreshMessagesMsg:
		// Silently refresh messages for current chat
		if m.currentChatID != "" {
			return m, tea.Batch(m.loadMessages(m.currentChatID), tickRefreshMessages())
		}
		return m, tickRefreshMessages()

	case MessageSentMsg:
		// Reload messages immediately after sending and scroll to bottom.
		return m, m.loadMessagesAfterSend(m.currentChatID)

	case NewMessageMsg:
		// New message received via dispatcher
		if m.messages.ChatID() == msg.Message.ChatID {
			m.messages.AddMessage(msg.Message)
		}
		return m, nil

	case ErrorMsg:
		m.statusBar.SetStatus(fmt.Sprintf("Error: %v", msg.Err))
		return m, nil

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.layout = computeLayout(m.width, m.height)

		// Update component sizes (accounting for borders)
		// Left panel: full LeftW, components inside handle their own width
		leftContentW := m.layout.LeftW - 4 // Account for border
		if leftContentW < 1 {
			leftContentW = 1
		}

		// Right panel: full RightW
		rightContentW := m.layout.RightW - 4 // Account for border
		if rightContentW < 1 {
			rightContentW = 1
		}

		// Fixed input height of 5 lines
		inputH := 7
		messagesH := m.layout.ContentH - inputH - 2
		if messagesH < 1 {
			messagesH = 1
		}

		m.chats.SetSize(leftContentW, m.layout.ContentH-4)
		m.messages.SetSize(rightContentW, messagesH)
		m.input.SetSize(rightContentW, inputH)
		m.statusBar.SetSize(m.width)

	case tea.KeyMsg:
		// Global keys
		if key.Matches(msg, m.keys.Quit) {
			return m, tea.Quit
		}

		// Handle session deletion confirmation
		if m.authState == authStateConfirmDelete {
			switch msg.String() {
			case "y", "Y":
				// Stop telegram client
				if m.tgClient != nil {
					m.tgClient.Stop()
				}

				// Delete session file
				homeDir, err := os.UserHomeDir()
				if err == nil {
					sessionPath := filepath.Join(homeDir, ".tergram", "session.json")
					os.Remove(sessionPath)
				}

				// Quit app so user can restart to login again
				m.statusBar.SetStatus("Session deleted. Exiting...")
				return m, tea.Quit
			case "n", "N", "esc":
				m.statusBar.SetStatus("")
				m.authState = authStateReady
			}
			return m, nil
		}

		// Handle auth code input
		if m.authState == authStateWaitingCode {
			switch msg.String() {
			case "enter":
				if m.codeInput != "" {
					code := m.codeInput
					m.codeInput = ""
					m.statusBar.SetStatus("Authenticating...")

					// Ensure we don't block if a previous value is still buffered.
					select {
					case <-m.codeChan:
					default:
					}
					m.codeChan <- code
					// Auth goroutine will emit AuthSuccessMsg/AuthErrorMsg.
					return m, nil
				}
			case "backspace", "delete":
				if len(m.codeInput) > 0 {
					m.codeInput = m.codeInput[:len(m.codeInput)-1]
				}
			default:
				if len(msg.String()) == 1 {
					m.codeInput += msg.String()
				}
			}
			return m, nil
		}

		// Handle 2FA password input
		if m.authState == authStateWaitingPassword {
			switch msg.String() {
			case "enter":
				if m.passwordInput != "" {
					password := m.passwordInput
					m.passwordInput = ""
					m.statusBar.SetStatus("Verifying password...")

					// Ensure we don't block if a previous value is still buffered.
					select {
					case <-m.passwordChan:
					default:
					}
					m.passwordChan <- password
					// Auth goroutine will emit AuthSuccessMsg/AuthErrorMsg.
					return m, nil
				}
			case "backspace", "delete":
				if len(m.passwordInput) > 0 {
					m.passwordInput = m.passwordInput[:len(m.passwordInput)-1]
				}
			default:
				if len(msg.String()) == 1 {
					m.passwordInput += msg.String()
				}
			}
			return m, nil
		}

		// Handle input mode separately
		if m.focus == focusInput {
			switch msg.String() {
			case "esc":
				m.input.Blur()
				m.focus = focusMessages
				m.statusBar.SetFocus(statusbar.FocusMessages)
				return m, nil
			case "ctrl+j": // Ctrl+j for newline
				// Manually insert newline into textarea
				m.input.InsertNewline()
				return m, nil
			case "enter": // Enter to send
				// Send message via Telegram
				if text := m.input.Value(); text != "" {
					// Add optimistic message
					newMsg := domain.Message{
						ID:        "sending",
						ChatID:    m.messages.ChatID(),
						From:      "Me",
						Text:      text,
						Timestamp: time.Now(),
						IsMe:      true,
					}
					m.messages.AddMessage(newMsg)
					m.input.Reset()
					cmds = append(cmds, m.sendMessage(text))
				}
				m.input.Blur()
				m.focus = focusMessages
				m.statusBar.SetFocus(statusbar.FocusMessages)
				return m, tea.Batch(cmds...)
			}
			// Pass other keys to textarea
			m.input, cmd = m.input.Update(msg)
			return m, cmd
		}

		// Focus switching
		switch {
		case key.Matches(msg, m.keys.FocusChatList):
			m.focus = focusChatList
			m.statusBar.SetFocus(statusbar.FocusChatList)
		case key.Matches(msg, m.keys.FocusMessages):
			if m.messages.ChatID() != "" {
				m.focus = focusMessages
				m.statusBar.SetFocus(statusbar.FocusMessages)
			}
		case key.Matches(msg, m.keys.FocusInput):
			// Don't switch to input mode if chatlist is in filter mode
			if m.messages.ChatID() != "" && !m.chats.IsFiltering() {
				m.focus = focusInput
				m.statusBar.SetFocus(statusbar.FocusInput)

				// Fixed height for input
				rightContentW := m.layout.RightW - 4
				if rightContentW < 1 {
					rightContentW = 1
				}

				m.input.SetSize(rightContentW, 5)
				cmds = append(cmds, m.input.Focus())
			}
		case key.Matches(msg, m.keys.DeleteSession):
			// Don't delete if in filter mode
			if !m.chats.IsFiltering() {
				m.authState = authStateConfirmDelete
				m.statusBar.SetStatus("Delete session? (y/n)")
			}
		case key.Matches(msg, m.keys.Reload):
			// Don't reload if in filter mode
			if !m.chats.IsFiltering() {
				if m.focus == focusChatList {
					// Reload chat list
					m.statusBar.SetStatus("Reloading chats...")
					cmds = append(cmds, m.loadChats)
				} else if m.focus == focusMessages && m.currentChatID != "" {
					// Reload messages
					m.statusBar.SetStatus("Reloading messages...")
					m.lastLoadTime = time.Time{} // Reset rate limit for manual reload
					cmds = append(cmds, m.loadMessages(m.currentChatID))
				}
			}
		}

		// Handle navigation based on focus
		switch m.focus {
		case focusChatList:
			// Vim keys for chat list
			switch {
			case key.Matches(msg, m.keys.Down):
				m.chats, cmd = m.chats.Update(tea.KeyMsg{Type: tea.KeyDown})
				cmds = append(cmds, cmd)
			case key.Matches(msg, m.keys.Up):
				m.chats, cmd = m.chats.Update(tea.KeyMsg{Type: tea.KeyUp})
				cmds = append(cmds, cmd)
			case key.Matches(msg, m.keys.Enter), key.Matches(msg, m.keys.Right):
				// Select chat and load messages from Telegram with rate limiting
				chatID := m.chats.SelectedChatID()
				if chatID != "" && chatID != m.currentChatID {
					m.currentChatID = chatID
					m.focus = focusMessages
					m.statusBar.SetFocus(statusbar.FocusMessages)

					if m.tgClient == nil {
						m.loadMockMessages(chatID)
					} else {
						// Check rate limit
						if time.Since(m.lastLoadTime) < 2*time.Second {
							m.statusBar.SetStatus("Rate limited - wait 2s between chats")
						} else {
							m.statusBar.SetStatus("Loading messages...")
							cmds = append(cmds, m.loadMessages(chatID))

							// Mark as read in background
							if m.tgClient != nil {
								go func() {
									_ = m.tgClient.MarkAsRead(m.ctx, chatID)
								}()
							}
						}
					}
				} else if chatID == m.currentChatID {
					// Just switch focus, don't reload
					m.focus = focusMessages
					m.statusBar.SetFocus(statusbar.FocusMessages)
				}
			default:
				m.chats, cmd = m.chats.Update(msg)
				cmds = append(cmds, cmd)
			}

		case focusMessages:
			switch {
			case key.Matches(msg, m.keys.Left):
				m.focus = focusChatList
				m.statusBar.SetFocus(statusbar.FocusChatList)
			default:
				m.messages, cmd = m.messages.Update(msg)
				cmds = append(cmds, cmd)
			}
		}
	}

	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	// Auth screens with overlay style
	if m.authState == authStateWaitingCode {
		overlay := overlayStyle.Copy().BorderForeground(lipgloss.Color("6"))

		content := fmt.Sprintf("🔐 Telegram Authentication\n\n"+
			"Enter auth code: %s\n\n"+
			"Press Enter to submit", m.codeInput)

		overlayBox := overlay.Render(content)

		// Center on screen
		if m.width > 0 && m.height > 0 {
			return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, overlayBox)
		}
		return overlayBox
	}

	if m.authState == authStateWaitingPassword {
		overlay := overlayStyle.Copy().BorderForeground(lipgloss.Color("6"))

		// Mask password with asterisks
		maskedPassword := strings.Repeat("*", len(m.passwordInput))

		content := fmt.Sprintf("🔐 Two-Factor Authentication\n\n"+
			"Enter 2FA password: %s\n\n"+
			"Press Enter to submit", maskedPassword)

		overlayBox := overlay.Render(content)

		// Center on screen
		if m.width > 0 && m.height > 0 {
			return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, overlayBox)
		}
		return overlayBox
	}

	if m.authState == authStateInit {
		overlay := overlayStyle.Copy().BorderForeground(lipgloss.Color("3"))

		overlayBox := overlay.Render("🔄 Authenticating with Telegram...\n\nPlease wait...")

		if m.width > 0 && m.height > 0 {
			return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, overlayBox)
		}
		return overlayBox
	}

	if m.authState == authStateError {
		overlay := overlayStyle.Copy().BorderForeground(lipgloss.Color("1"))

		content := fmt.Sprintf("❌ Authentication Error\n\n%v\n\nPress q to quit", m.authError)
		overlayBox := overlay.Render(content)

		if m.width > 0 && m.height > 0 {
			return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, overlayBox)
		}
		return overlayBox
	}

	if m.width == 0 {
		return "Loading..."
	}

	// Create title bar with padding
	titleText := titleTextStyle.Foreground(styles.Base2).Render("╔═══ TERGRAM ═══╗")

	titleBar := lipgloss.NewStyle().
		Width(m.width).
		Background(styles.Base03).
		PaddingTop(1).
		Align(lipgloss.Center).
		Render(titleText)

	// Left panel with focus outline (4 sides)
	leftBorder := lipgloss.NormalBorder()
	leftBorderColor := styles.Base01
	if m.focus == focusChatList {
		leftBorder = lipgloss.ThickBorder()
		leftBorderColor = styles.Cyan
	}

	left := lipgloss.NewStyle().
		Border(leftBorder). // All 4 sides
		BorderForeground(leftBorderColor).
		Width(m.layout.LeftW).
		Height(m.layout.ContentH).
		Render(m.chats.View())

	// Right panel with focus outline (4 sides)
	rightBorder := lipgloss.NormalBorder()
	rightBorderColor := styles.Base01
	if m.focus == focusMessages || m.focus == focusInput {
		rightBorder = lipgloss.ThickBorder()
		rightBorderColor = styles.Cyan
	}

	messagesView := m.messages.View()
	inputView := m.input.View()
	rightContent := lipgloss.JoinVertical(
		lipgloss.Left,
		messagesView,
		inputView,
	)

	right := lipgloss.NewStyle().
		Border(rightBorder). // All 4 sides
		BorderForeground(rightBorderColor).
		Width(m.layout.RightW).
		Height(m.layout.ContentH).
		Render(rightContent)

	// Combine panels (borders are on panels themselves)
	main := lipgloss.JoinHorizontal(lipgloss.Top, left, right)

	// Create border around everything
	contentWithBorder := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.Base01).
		Render(main)

	// Add title bar at top and status bar at bottom
	return lipgloss.JoinVertical(lipgloss.Left, titleBar, contentWithBorder, m.statusBar.View())
}

func (m Model) lookupChatTitle(chatID string) string {
	for _, c := range m.chatsData {
		if c.ID == chatID {
			return c.Title
		}
	}
	return ""
}
