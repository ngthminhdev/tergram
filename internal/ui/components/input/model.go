package input

import (
	styles "tergram/internal/ui"

	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	inputStyle = lipgloss.NewStyle().
			Foreground(styles.Base0).
			Background(styles.Base03).
			Padding(0, 1)

	promptStyle = lipgloss.NewStyle().
			Foreground(styles.Cyan).
			Bold(true)
)

type Model struct {
	textArea textarea.Model
	width    int
	height   int
	active   bool
}

func New() Model {
	ta := textarea.New()
	ta.Placeholder = "Type a message..."
	ta.CharLimit = 4000
	ta.ShowLineNumbers = false
	ta.SetWidth(50)
	ta.SetHeight(1)

	// Solarized colors for textarea
	ta.FocusedStyle.CursorLine = lipgloss.NewStyle().
		Background(styles.Base02)
	ta.FocusedStyle.Base = lipgloss.NewStyle().
		Foreground(styles.Base0).
		Background(styles.Base03)
	ta.BlurredStyle.Base = lipgloss.NewStyle().
		Foreground(styles.Base01).
		Background(styles.Base03)

	return Model{
		textArea: ta,
		active:   false,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	if !m.active {
		return m, nil
	}

	var cmd tea.Cmd
	m.textArea, cmd = m.textArea.Update(msg)
	return m, cmd
}

func (m Model) View() string {
	if !m.active {
		hint := styles.Muted.Render("[ Press \"i\" to write a message... ]")
		inactiveBox := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(styles.Base01).
			Background(styles.Base03).
			Padding(0, 1).
			Width(m.width).
			Height(8).
			Render(hint)
		return inactiveBox
	}

	// Active: show full height textarea
	prompt := promptStyle.Render("")
	content := prompt + m.textArea.View()

	boxW := m.width
	if boxW < 0 {
		boxW = 0
	}

	inputBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.Cyan).
		Background(styles.Base03).
		Padding(0, 1).
		Width(boxW).
		Height(m.height).
		Render(content)

	return inputBox
}

func (m *Model) SetSize(w, h int) {
	if w < 0 {
		w = 0
	}
	if h < 8 {
		h = 8
	}
	m.width = w
	m.height = h

	// Border (2) + padding (2) + prompt (~2) => usable space
	innerW := w - 6
	if innerW < 0 {
		innerW = 0
	}
	innerH := h - 1
	if innerH < 1 {
		innerH = 1
	}

	m.textArea.SetWidth(innerW)
	m.textArea.SetHeight(innerH)
}

func (m *Model) Focus() tea.Cmd {
	m.active = true
	return m.textArea.Focus()
}

func (m *Model) Blur() {
	m.active = false
	m.textArea.Blur()
}

func (m Model) Value() string {
	return m.textArea.Value()
}

func (m *Model) Reset() {
	m.textArea.Reset()
}

func (m Model) Active() bool {
	return m.active
}

func (m *Model) InsertNewline() {
	m.textArea.InsertString("\n")
}
