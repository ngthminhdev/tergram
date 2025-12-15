package input

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	inputStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00ff00")).
			Background(lipgloss.Color("#000000")).
			Padding(0, 1)

	promptStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00ff00")).
			Bold(true)
)

type Model struct {
	textInput textinput.Model
	width     int
	active    bool
}

func New() Model {
	ti := textinput.New()
	ti.Placeholder = "Type a message..."
	ti.CharLimit = 1000
	ti.Width = 50

	return Model{
		textInput: ti,
		active:    false,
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
	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

func (m Model) View() string {
	prompt := promptStyle.Render("> ")

	var content string
	if !m.active {
		hint := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#666666")).
			Render("[ Press \"i\" to write a message... ]")
		content = prompt + hint
	} else {
		content = prompt + m.textInput.View()
	}

	// Add border to match header style
	boxW := m.width
	if boxW < 0 {
		boxW = 0
	}
	inputBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#00aa00")).
		Padding(0, 1).
		Width(boxW).
		Render(content)

	return inputBox
}

func (m *Model) SetSize(w int) {
	if w < 0 {
		w = 0
	}
	m.width = w
	// Border (2) + padding (2) + prompt (2) => keep some room
	inner := w - 6
	if inner < 0 {
		inner = 0
	}
	m.textInput.Width = inner
}

func (m *Model) Focus() tea.Cmd {
	m.active = true
	return m.textInput.Focus()
}

func (m *Model) Blur() {
	m.active = false
	m.textInput.Blur()
}

func (m Model) Value() string {
	return m.textInput.Value()
}

func (m *Model) Reset() {
	m.textInput.Reset()
}

func (m Model) Active() bool {
	return m.active
}
