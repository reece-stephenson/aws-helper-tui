package ui

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/google/uuid"

	"github.com/bbdnet/aws-tui/internal/aws"
)

// ResourceDetailView shows the key/value fields of a single resource.
// Press J to toggle between formatted and raw JSON views.
type ResourceDetailView struct {
	id       string
	resource aws.Resource
	vp       viewport.Model
	showJSON bool
	width    int
	height   int
}

func NewResourceDetailView(r aws.Resource) *ResourceDetailView {
	vp := viewport.New(80, 20)
	v := &ResourceDetailView{
		id:       uuid.New().String(),
		resource: r,
		vp:       vp,
	}
	v.updateContent()
	return v
}

func (v *ResourceDetailView) ID() string    { return v.id }
func (v *ResourceDetailView) Title() string { return v.resource.Name }
func (v *ResourceDetailView) Init() tea.Cmd { return nil }

func (v *ResourceDetailView) Update(msg tea.Msg) (View, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		v.width = msg.Width
		v.height = msg.Height
		v.vp.Width = msg.Width
		v.vp.Height = msg.Height - 4 // breadcrumb + statusbar + mode line + padding
		v.updateContent()

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, detailKeys.ToggleJSON):
			v.showJSON = !v.showJSON
			v.updateContent()
			return v, nil
		}
		var cmd tea.Cmd
		v.vp, cmd = v.vp.Update(msg)
		cmds = append(cmds, cmd)
	}

	return v, tea.Batch(cmds...)
}

func (v *ResourceDetailView) updateContent() {
	if v.showJSON {
		pretty, err := json.MarshalIndent(v.resource.Fields, "", "  ")
		if err != nil {
			v.vp.SetContent(string(v.resource.RawJSON))
		} else {
			v.vp.SetContent(string(pretty))
		}
	} else {
		v.vp.SetContent(v.formatFields())
	}
	v.vp.SetYOffset(0)
}

func (v *ResourceDetailView) formatFields() string {
	if len(v.resource.Fields) == 0 {
		return mutedStyle.Render("  (no fields)")
	}

	keys := make([]string, 0, len(v.resource.Fields))
	for k := range v.resource.Fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var sb strings.Builder
	for _, k := range keys {
		val := v.resource.Fields[k]
		valStr := fmt.Sprintf("%v", val)
		sb.WriteString(fmt.Sprintf("  %s  %s\n",
			helpKeyStyle.Render(fmt.Sprintf("%-30s", k)),
			valStr,
		))
	}
	return sb.String()
}

func (v *ResourceDetailView) View() string {
	mode := mutedStyle.Render("[formatted · J for JSON]")
	if v.showJSON {
		mode = mutedStyle.Render("[JSON · J for formatted]")
	}
	return fmt.Sprintf("%s\n%s", mode, v.vp.View())
}
