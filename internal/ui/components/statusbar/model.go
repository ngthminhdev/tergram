package statusbar

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00ff00")).
			Background(lipgloss.Color("#000000")).
			Bold(true).
			Padding(0, 1)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00ff00")).
			Background(lipgloss.Color("#000000")).
			Padding(0, 1).
			Align(lipgloss.Right)
)

type FocusArea int

const (
	FocusChatList FocusArea = iota
	FocusMessages
	FocusInput
)

type Model struct {
	width       int
	currentChat string
	focusArea   FocusArea
	status      string
}

func New() Model {
	return Model{
		focusArea: FocusChatList,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	return m, nil
}

func (m Model) View() string {
	var mode string
	var help string

	// Show custom status if set
	if m.status != "" {
		mode = statusStyle.Render(fmt.Sprintf(" MODE: NORMAL (Vim style) | UTF-8 | %s ", m.status))
		return lipgloss.NewStyle().
			Width(m.width).
			Background(lipgloss.Color("#000000")).
			Foreground(lipgloss.Color("#00ff00")).
			Render(mode)
	}

	// Status text based on focus area
	var focusText string
	switch m.focusArea {
	case FocusChatList:
		focusText = "Chat List"
		help = "j/k:nav • enter:select • f:filter • r:reload • x:logout"
	case FocusMessages:
		focusText = "Messages"
		help = "j/k:scroll • i:insert • h:back • r:reload"
	case FocusInput:
		focusText = "INSERT"
		help = "esc:normal • enter:send"
	}

	mode = fmt.Sprintf(" MODE: %s (Vim style) | UTF-8 ", focusText)

	left := statusStyle.Render(mode)
	right := helpStyle.Render(help + " ")

	// Calculate spacing
	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 0 {
		gap = 0
	}

	return lipgloss.NewStyle().
		Width(m.width).
		Background(lipgloss.Color("#000000")).
		Render(lipgloss.JoinHorizontal(lipgloss.Top,
			left,
			statusStyle.Width(gap).Render(""),
			right,
		))
}

func (m *Model) SetSize(w int) {
	m.width = w
}

func (m *Model) SetChat(chatName string) {
	m.currentChat = chatName
}

func (m *Model) SetFocus(focus FocusArea) {
	m.focusArea = focus
}

func (m *Model) SetStatus(status string) {
	m.status = status
}

func (m Model) Focus() FocusArea {
	return m.focusArea
}
