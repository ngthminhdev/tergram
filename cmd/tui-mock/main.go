package main

import (
	"fmt"
	"os"
	"tergram/internal/app"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	// Use mock mode - no auth required
	m := app.NewMockModel()

	p := tea.NewProgram(m, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}
