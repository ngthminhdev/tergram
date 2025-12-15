package messages

import (
	"fmt"
	"strings"
	"tergram/internal/domain"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	// Bearded Solarized theme colors
	// My messages - green/teal accent
	myMessageStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#839496")). // base0
			Background(lipgloss.Color("#073642")). // base02
			Padding(0, 1).
			MarginTop(0).
			MarginBottom(1).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#2aa198")) // cyan

	// Their messages - blue accent
	theirMessageStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#839496")). // base0
				Background(lipgloss.Color("#002b36")). // base03
				Padding(0, 1).
				MarginTop(0).
				MarginBottom(1).
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("#268bd2")) // blue

	timestampStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#586e75")). // base01
			Faint(true)

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#b58900")). // yellow
			Background(lipgloss.Color("#073642")). // base02
			Padding(0, 1).
			Width(100)

	// Solarized accent colors for different users
	userColors = []string{
		"#268bd2", // blue
		"#2aa198", // cyan
		"#859900", // green
		"#b58900", // yellow
		"#cb4b16", // orange
		"#dc322f", // red
		"#d33682", // magenta
		"#6c71c4", // violet
	}
)

// getUserColor returns a consistent color for a username
func getUserColor(username string) string {
	if username == "" {
		return userColors[0]
	}
	hash := 0
	for _, c := range username {
		hash = hash*31 + int(c)
	}
	// Ensure positive index
	index := hash % len(userColors)
	if index < 0 {
		index = -index
	}
	return userColors[index]
}

type Model struct {
	viewport viewport.Model
	messages []domain.Message
	chatID   string
	chatName string
	width    int
	height   int
}

func New() Model {
	vp := viewport.New(0, 0)
	return Model{
		viewport: vp,
		messages: []domain.Message{},
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Handle vim-style navigation
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("k", "up"))):
			m.viewport.LineUp(1)
		case key.Matches(msg, key.NewBinding(key.WithKeys("j", "down"))):
			m.viewport.LineDown(1)
		case key.Matches(msg, key.NewBinding(key.WithKeys("u", "ctrl+u"))):
			m.viewport.HalfViewUp()
		case key.Matches(msg, key.NewBinding(key.WithKeys("d", "ctrl+d"))):
			m.viewport.HalfViewDown()
		case key.Matches(msg, key.NewBinding(key.WithKeys("g"))):
			m.viewport.GotoTop()
		case key.Matches(msg, key.NewBinding(key.WithKeys("G"))):
			m.viewport.GotoBottom()
		}
	}

	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m Model) View() string {
	// Header with chat name and type
	chatType := "PUBLIC"
	if m.chatName == "Mom" || m.chatName == "Boss" {
		chatType = "PRIVATE"
	}

	header := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#00ff00")).
		Bold(true).
		Render(fmt.Sprintf("%s  %s", m.chatName, chatType))

	memberCount := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#666666")).
		Render("3 members | 2 online")

	headerContent := lipgloss.JoinVertical(lipgloss.Left, header, memberCount)

	headerBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#00aa00")).
		Padding(0, 1).
		Width(m.width).
		Render(headerContent)

	headerText := headerBox

	if len(m.messages) == 0 {
		emptyMsg := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#666666")).
			Render("No messages yet.\n\nPress 'i' to start typing...")

		return lipgloss.JoinVertical(lipgloss.Left,
			headerText,
			"",
			emptyMsg,
		)
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		headerText,
		"",
		m.viewport.View(),
	)
}

func (m *Model) SetSize(w, h int) {
	m.width = w
	m.height = h
	m.viewport.Width = w
	// Reserve 4 lines for header box (with border)
	viewH := h - 5
	if viewH < 0 {
		viewH = 0
	}
	m.viewport.Height = viewH
	m.updateContent()
}

func (m *Model) SetChat(chatID, chatName string, messages []domain.Message) {
	m.chatID = chatID
	m.chatName = chatName
	m.messages = messages
	m.updateContent()
	// Only go to bottom on initial load (new chat)
	if len(messages) > 0 {
		m.viewport.GotoBottom()
	}
}

// UpdateMessages updates messages without changing scroll position
func (m *Model) UpdateMessages(messages []domain.Message) {
	// Save current scroll position
	yOffset := m.viewport.YOffset

	m.messages = messages
	m.updateContent()

	// Restore scroll position
	m.viewport.YOffset = yOffset
}

func (m *Model) AddMessage(msg domain.Message) {
	m.messages = append(m.messages, msg)
	m.updateContent()
	// Go to bottom when adding new message (user sent or received while at bottom)
	m.viewport.GotoBottom()
}

func (m Model) ChatID() string {
	return m.chatID
}

func (m *Model) updateContent() {
	var content strings.Builder

	for _, msg := range m.messages {
		timeStr := timestampStyle.Render(msg.Timestamp.Format("15:04"))

		// Skip "System:" prefix
		displayName := msg.From
		if displayName == "System" {
			displayName = ""
		}

		if msg.IsMe {
			// My messages - push to far right (no name display)
			text := fmt.Sprintf("%s\n%s", timeStr, msg.Text)

			// Create message box with max 60% width
			maxWidth := (m.width * 6) / 10
			if maxWidth > m.width-4 {
				maxWidth = m.width - 4
			}
			msgBox := myMessageStyle.Width(maxWidth).Render(text)

			// Place at right edge using lipgloss.PlaceHorizontal
			line := lipgloss.PlaceHorizontal(m.width, lipgloss.Right, msgBox)
			content.WriteString(line)
		} else {
			// Their messages - left aligned with colored name
			text := msg.Text
			var unreadIndicator string
			if msg.Unread {
				unreadIndicator = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#dc322f")). // red
					Bold(true).
					Render("● ")
			}

			if displayName != "" {
				// Create colored name style
				userColor := getUserColor(displayName)
				nameStyle := lipgloss.NewStyle().
					Foreground(lipgloss.Color(userColor)).
					Bold(true)
				coloredName := nameStyle.Render(displayName)

				text = fmt.Sprintf("%s%s  %s\n%s", unreadIndicator, coloredName, timeStr, msg.Text)
			} else {
				text = fmt.Sprintf("%s%s\n%s", unreadIndicator, timeStr, msg.Text)
			}

			// Create custom style with user's color for border
			msgStyle := theirMessageStyle
			if displayName != "" {
				msgStyle = msgStyle.Copy().BorderForeground(lipgloss.Color(getUserColor(displayName)))
			}

			// Add red border for unread messages
			if msg.Unread {
				msgStyle = msgStyle.Copy().BorderForeground(lipgloss.Color("#dc322f"))
			}

			line := msgStyle.Width(m.width/2 - 4).Render(text)
			content.WriteString(line)
		}
		content.WriteString("\n")
	}

	m.viewport.SetContent(content.String())
}
