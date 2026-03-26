package ui

import "github.com/charmbracelet/bubbles/key"

type keyMap struct {
	Up         key.Binding
	Down       key.Binding
	Enter      key.Binding
	Back       key.Binding
	Quit       key.Binding
	Palette    key.Binding
	Profile    key.Binding
	Region     key.Binding
	ToggleJSON key.Binding
	Filter     key.Binding
	Help       key.Binding
	Refresh    key.Binding
}

var globalKeys = keyMap{
	Quit:    key.NewBinding(key.WithKeys("ctrl+c", "q"), key.WithHelp("q", "quit")),
	Palette: key.NewBinding(key.WithKeys(":"),           key.WithHelp(":", "command")),
	Profile: key.NewBinding(key.WithKeys("p"),           key.WithHelp("p", "profile")),
	Region:  key.NewBinding(key.WithKeys("r"),           key.WithHelp("r", "region")),
	Back:    key.NewBinding(key.WithKeys("esc"),         key.WithHelp("esc", "back")),
	Help:    key.NewBinding(key.WithKeys("?"),           key.WithHelp("?", "help")),
}

var listKeys = keyMap{
	Up:      key.NewBinding(key.WithKeys("up", "k"),   key.WithHelp("↑/k", "up")),
	Down:    key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
	Enter:   key.NewBinding(key.WithKeys("enter"),     key.WithHelp("enter", "select")),
	Filter:  key.NewBinding(key.WithKeys("/"),         key.WithHelp("/", "filter")),
	Refresh: key.NewBinding(key.WithKeys("ctrl+r"),    key.WithHelp("^r", "refresh")),
}

var detailKeys = keyMap{
	Up:         key.NewBinding(key.WithKeys("up", "k"),   key.WithHelp("↑/k", "scroll up")),
	Down:       key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "scroll down")),
	ToggleJSON: key.NewBinding(key.WithKeys("J"),         key.WithHelp("J", "toggle JSON")),
}
