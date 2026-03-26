package ui

import tea "github.com/charmbracelet/bubbletea"

// View is the interface all screens implement.
// The root model holds a stack of Views and delegates to the topmost one.
type View interface {
	Init() tea.Cmd
	Update(msg tea.Msg) (View, tea.Cmd)
	View() string
	Title() string
	ID() string
}
