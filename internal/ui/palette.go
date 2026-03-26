package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// Palette is the ':' command palette overlay.
type Palette struct {
	input textinput.Model
}

func newPalette() Palette {
	ti := textinput.New()
	ti.Placeholder = "ec2 · s3 · eks"
	ti.Width = 30
	return Palette{input: ti}
}

// show focuses the palette and returns its focus command.
func (p *Palette) show() tea.Cmd {
	p.input.SetValue("")
	return p.input.Focus()
}

// hide blurs the palette.
func (p *Palette) hide() {
	p.input.Blur()
}

// Update processes a key message while the palette is visible.
// Returns (updated palette, optional command, shouldClose).
func (p Palette) Update(msg tea.Msg) (Palette, tea.Cmd, bool) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, globalKeys.Back):
			p.hide()
			return p, nil, true
		case msg.Type == tea.KeyEnter:
			val := strings.TrimSpace(p.input.Value())
			p.hide()
			if val == "" {
				return p, nil, true
			}
			return p, func() tea.Msg { return NavigateMsg{Service: val} }, true
		}
	}
	var cmd tea.Cmd
	p.input, cmd = p.input.Update(msg)
	return p, cmd, false
}

func (p Palette) View() string {
	return paletteStyle.Render(
		mutedStyle.Render(":") + " " + p.input.View(),
	)
}
