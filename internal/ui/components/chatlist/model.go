package chatlist

import (
	"fmt"
	"strings"
	"tergram/internal/domain"
	styles "tergram/internal/ui"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type chatItem struct {
	chat domain.Chat
}

func (i chatItem) Title() string { return i.chat.Title }
func (i chatItem) Description() string {
	if i.chat.UnreadCount > 0 {
		// Highlight unread with theme accent
		unreadStyle := lipgloss.NewStyle().
			Foreground(styles.Orange).
			Bold(true)
		return unreadStyle.Render(fmt.Sprintf("● %d │ %s", i.chat.UnreadCount, i.chat.Last))
	}
	return i.chat.Last
}
func (i chatItem) FilterValue() string { return i.chat.Title }

type Model struct {
	list        list.Model
	allChats    []domain.Chat
	filterInput textinput.Model
	filtering   bool
}

func New(chats []domain.Chat) Model {
	items := make([]list.Item, 0, len(chats))
	for _, c := range chats {
		items = append(items, chatItem{chat: c})
	}

	// Create custom delegate with separator
	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.
		Foreground(styles.Base2).
		Background(styles.Base02).
		Bold(true).
		BorderForeground(styles.Violet)
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.
		Foreground(styles.Base1).
		Background(styles.Base02).
		BorderForeground(styles.Violet)

	// Add separator line between items
	delegate.SetSpacing(1)

	l := list.New(items, delegate, 0, 0)
	l.Title = "" // Remove default title
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.SetShowHelp(false)

	// Add vim keybindings to the list
	l.KeyMap.CursorUp.SetKeys("k", "up")
	l.KeyMap.CursorDown.SetKeys("j", "down")

	// Create filter input
	ti := textinput.New()
	ti.Placeholder = "Type to filter..."
	ti.CharLimit = 50

	return Model{
		list:        l,
		allChats:    chats,
		filterInput: ti,
		filtering:   false,
	}
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	var cmd tea.Cmd

	// Handle filter mode
	if m.filtering {
		if keyMsg, ok := msg.(tea.KeyMsg); ok {
			switch keyMsg.String() {
			case "esc":
				// Exit filter mode
				m.filtering = false
				m.filterInput.Blur()
				m.filterInput.SetValue("")
				// Restore all chats
				m.applyFilter("")
				return m, nil
			case "enter":
				// Apply filter and exit filter mode
				m.filtering = false
				m.filterInput.Blur()
				return m, nil
			}
		}

		// Update filter input
		m.filterInput, cmd = m.filterInput.Update(msg)
		// Apply filter as user types
		m.applyFilter(m.filterInput.Value())
		return m, cmd
	}

	// Handle vim keybindings explicitly
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch {
		case key.Matches(keyMsg, key.NewBinding(key.WithKeys("f", "F"))):
			// Enter filter mode
			m.filtering = true
			m.filterInput.Focus()
			return m, textinput.Blink
		case key.Matches(keyMsg, key.NewBinding(key.WithKeys("k", "up"))):
			m.list, cmd = m.list.Update(tea.KeyMsg{Type: tea.KeyUp})
			return m, cmd
		case key.Matches(keyMsg, key.NewBinding(key.WithKeys("j", "down"))):
			m.list, cmd = m.list.Update(tea.KeyMsg{Type: tea.KeyDown})
			return m, cmd
		}
	}

	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m *Model) applyFilter(filter string) {
	filter = strings.ToLower(strings.TrimSpace(filter))

	items := make([]list.Item, 0, len(m.allChats))
	for _, chat := range m.allChats {
		if filter == "" || strings.Contains(strings.ToLower(chat.Title), filter) {
			items = append(items, chatItem{chat: chat})
		}
	}

	m.list.SetItems(items)
}

func (m *Model) SetChats(chats []domain.Chat) {
	m.allChats = chats
	m.applyFilter(m.filterInput.Value())
}

func (m Model) IsEmpty() bool {
	return m.list.Items() == nil || len(m.list.Items()) == 0
}

func (m Model) IsFiltering() bool {
	return m.filtering
}

func (m Model) View() string {
	availableW := m.list.Width()
	if availableW <= 0 {
		availableW = 30
	}
	if availableW < 12 {
		availableW = 12
	}

	// Header with account info
	header := styles.AccountHeader.Render("TERGRAM")

	headerBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.Cyan).
		Background(styles.Base02).
		Padding(0, 1).
		Width(availableW).
		Render(header)

	if m.filtering {
		filterPrompt := styles.AccentText.Render("Filter: ")
		return lipgloss.JoinVertical(lipgloss.Left,
			headerBox,
			"",
			filterPrompt+m.filterInput.View(),
			m.list.View(),
		)
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		headerBox,
		"",
		m.list.View(),
	)
}

func (m *Model) SetSize(w, h int) {
	listH := h
	if m.filtering {
		listH = h - 1 // Reserve one line for filter input
	}
	m.list.SetSize(w, listH)
}

func (m Model) SelectedChatID() string {
	it, ok := m.list.SelectedItem().(chatItem)
	if !ok {
		return ""
	}
	return it.chat.ID
}
