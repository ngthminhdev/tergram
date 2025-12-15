package styles

import "github.com/charmbracelet/lipgloss"

var (
	// Terminal green theme colors
	GreenBright = lipgloss.Color("#00ff00")
	GreenDark   = lipgloss.Color("#00aa00")
	GreenMuted  = lipgloss.Color("#006600")
	Black       = lipgloss.Color("#000000")
	Gray        = lipgloss.Color("#333333")

	// Panel with green border
	Panel = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(GreenMuted).
		Padding(0, 1)

	PanelFocused = Panel.Copy().
			BorderForeground(GreenBright)

	// Header style
	Header = lipgloss.NewStyle().
		Bold(true).
		Foreground(GreenBright).
		Background(Black).
		Padding(0, 1)

	// User account header
	AccountHeader = lipgloss.NewStyle().
			Foreground(GreenBright).
			Background(Black).
			Bold(true)
)
