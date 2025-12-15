package app

import "github.com/charmbracelet/bubbles/key"

// KeyMap defines key bindings for the app
type KeyMap struct {
	// Navigation (vim-style)
	Up    key.Binding
	Down  key.Binding
	Left  key.Binding
	Right key.Binding

	// Focus switching
	FocusChatList key.Binding
	FocusMessages key.Binding
	FocusInput    key.Binding

	// Actions
	Enter         key.Binding
	Esc           key.Binding
	Reload        key.Binding
	DeleteSession key.Binding
	Quit          key.Binding
}

// DefaultKeyMap returns default key bindings
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Up: key.NewBinding(
			key.WithKeys("k", "up"),
			key.WithHelp("k/↑", "up"),
		),
		Down: key.NewBinding(
			key.WithKeys("j", "down"),
			key.WithHelp("j/↓", "down"),
		),
		Left: key.NewBinding(
			key.WithKeys("h", "left"),
			key.WithHelp("h/←", "left"),
		),
		Right: key.NewBinding(
			key.WithKeys("l", "right"),
			key.WithHelp("l/→", "right"),
		),
		FocusChatList: key.NewBinding(
			key.WithKeys("1", "ctrl+h"),
			key.WithHelp("1/ctrl+h", "focus chat list"),
		),
		FocusMessages: key.NewBinding(
			key.WithKeys("2", "ctrl+l"),
			key.WithHelp("2/ctrl+l", "focus messages"),
		),
		FocusInput: key.NewBinding(
			key.WithKeys("i", "enter"),
			key.WithHelp("i/enter", "focus input"),
		),
		Enter: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "select/send"),
		),
		Esc: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "back"),
		),
		Reload: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", "reload"),
		),
		DeleteSession: key.NewBinding(
			key.WithKeys("x"),
			key.WithHelp("x", "delete session"),
		),
		Quit: key.NewBinding(
			key.WithKeys("ctrl+c", "q"),
			key.WithHelp("ctrl+c/q", "quit"),
		),
	}
}
