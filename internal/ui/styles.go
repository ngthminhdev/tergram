package styles

import "github.com/charmbracelet/lipgloss"

// Dracula+ palette (terminal-friendly)
var (
	// Base/neutral
	Base03 = lipgloss.Color("#282A36") // background
	Base02 = lipgloss.Color("#44475A") // current line / panels
	Base01 = lipgloss.Color("#6272A4") // comments / muted
	Base00 = lipgloss.Color("#3A3C4E") // subtle contrast
	Base0  = lipgloss.Color("#F8F8F2") // foreground
	Base1  = lipgloss.Color("#E6E6E0") // softer foreground
	Base2  = lipgloss.Color("#F8F8F2") // strong foreground
	Base3  = lipgloss.Color("#FFFFFF") // brightest

	// Accents
	Yellow  = lipgloss.Color("#F1FA8C")
	Orange  = lipgloss.Color("#FFB86C")
	Red     = lipgloss.Color("#FF5555")
	Magenta = lipgloss.Color("#FF79C6")
	Violet  = lipgloss.Color("#BD93F9")
	Blue    = lipgloss.Color("#6272A4")
	Cyan    = lipgloss.Color("#8BE9FD")
	Green   = lipgloss.Color("#50FA7B")
)

var (
	// Panel without border (border is on outer container)
	Panel = lipgloss.NewStyle().
		Padding(0, 1)

	PanelFocused = Panel.Copy()

	// Header style
	Header = lipgloss.NewStyle().
		Bold(true).
		Foreground(Base2).
		Background(Base02).
		Padding(0, 1)

	// User account header
	AccountHeader = lipgloss.NewStyle().
			Foreground(Cyan).
			Background(Base02).
			Bold(true)

	// Muted helper text
	Muted = lipgloss.NewStyle().
		Foreground(Base01)

	AccentText = lipgloss.NewStyle().
			Foreground(Cyan)

	WarningText = lipgloss.NewStyle().
			Foreground(Orange)

	TitleBar = lipgloss.NewStyle().
			Foreground(Base2).
			Background(Base03).
			Bold(true)
)
