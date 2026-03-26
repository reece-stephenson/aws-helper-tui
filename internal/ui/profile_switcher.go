package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/google/uuid"

	"github.com/bbdnet/aws-tui/internal/aws"
)

// ProfileSwitcherView is an overlay that lets the user pick an AWS profile.
type ProfileSwitcherView struct {
	id       string
	profiles []aws.Profile
	cursor   int
	width    int
	height   int
}

func NewProfileSwitcherView(profiles []aws.Profile) *ProfileSwitcherView {
	return &ProfileSwitcherView{
		id:       uuid.New().String(),
		profiles: profiles,
	}
}

func (v *ProfileSwitcherView) ID() string    { return v.id }
func (v *ProfileSwitcherView) Title() string { return "Profile" }
func (v *ProfileSwitcherView) Init() tea.Cmd { return nil }

func (v *ProfileSwitcherView) Update(msg tea.Msg) (View, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		v.width = msg.Width
		v.height = msg.Height

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, listKeys.Up):
			if v.cursor > 0 {
				v.cursor--
			}
		case key.Matches(msg, listKeys.Down):
			if v.cursor < len(v.profiles)-1 {
				v.cursor++
			}
		case key.Matches(msg, listKeys.Enter):
			if v.cursor < len(v.profiles) {
				p := v.profiles[v.cursor]
				return v, func() tea.Msg {
					return ProfileChangedMsg{Profile: p.Name, Region: p.Region}
				}
			}
		}
	}
	return v, nil
}

func (v *ProfileSwitcherView) View() string {
	var sb strings.Builder
	sb.WriteString("\n")
	sb.WriteString(titleStyle.Render("  Select AWS Profile") + "\n\n")

	for i, p := range v.profiles {
		cursor := "  "
		label := fmt.Sprintf("%s  %s", p.Name, mutedStyle.Render("("+p.Region+")"))
		if i == v.cursor {
			cursor = "> "
			label = tableSelectedStyle.Render(fmt.Sprintf("%s  %s", p.Name, "("+p.Region+")"))
		}
		sb.WriteString(fmt.Sprintf("  %s%s\n", cursor, label))
	}

	sb.WriteString("\n")
	sb.WriteString(mutedStyle.Render("  enter select  esc cancel"))
	return sb.String()
}
