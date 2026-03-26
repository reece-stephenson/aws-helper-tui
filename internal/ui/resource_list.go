package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/google/uuid"

	"github.com/bbdnet/aws-tui/internal/aws"
)

type loadState int

const (
	loadStateIdle loadState = iota
	loadStateLoading
	loadStateLoaded
	loadStateError
)

// ResourceListView is the generic paginated/filterable resource list.
// It is used by EC2, S3, and EKS — both for top-level lists and drill-downs.
type ResourceListView struct {
	id         string
	provider   aws.ResourceProvider
	client     *aws.ClientFactory
	parentID   string // non-empty when this is a drill-down view
	isDescribe bool   // calls provider.Describe(parentID) when true

	tbl         table.Model
	spin        spinner.Model
	filterInput textinput.Model
	filterMode  bool

	resources []aws.Resource // all loaded
	filtered  []aws.Resource // after filter

	loadState loadState
	err       error

	width  int
	height int
}

func NewResourceListView(provider aws.ResourceProvider, client *aws.ClientFactory) *ResourceListView {
	return makeView(provider, client, "", false)
}

func NewDescribeListView(provider aws.ResourceProvider, client *aws.ClientFactory, parentID string) *ResourceListView {
	return makeView(provider, client, parentID, true)
}

func makeView(provider aws.ResourceProvider, client *aws.ClientFactory, parentID string, isDescribe bool) *ResourceListView {
	sp := spinner.New(
		spinner.WithSpinner(spinner.Dot),
		spinner.WithStyle(lipgloss.NewStyle().Foreground(colorPrimary)),
	)

	ti := textinput.New()
	ti.Placeholder = "filter..."

	tbl := table.New(table.WithFocused(true))
	ts := table.DefaultStyles()
	ts.Header = tableHeaderStyle
	ts.Selected = tableSelectedStyle
	ts.Cell = tableCellStyle
	tbl.SetStyles(ts)

	return &ResourceListView{
		id:          uuid.New().String(),
		provider:    provider,
		client:      client,
		parentID:    parentID,
		isDescribe:  isDescribe,
		tbl:         tbl,
		spin:        sp,
		filterInput: ti,
		loadState:   loadStateIdle,
	}
}

func (v *ResourceListView) ID() string       { return v.id }
func (v *ResourceListView) HandlesEsc() bool { return v.filterMode }
func (v *ResourceListView) CapturesInput() bool { return v.filterMode }

func (v *ResourceListView) Title() string {
	name := strings.ToUpper(v.provider.Name())
	if v.isDescribe && v.parentID != "" {
		return name + " > " + v.parentID
	}
	return name
}

func (v *ResourceListView) Init() tea.Cmd {
	v.loadState = loadStateLoading
	return tea.Batch(v.spin.Tick, v.loadCmd())
}

func (v *ResourceListView) loadCmd() tea.Cmd {
	id := v.id
	provider := v.provider
	parentID := v.parentID
	isDescribe := v.isDescribe

	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		var resources []aws.Resource
		var err error
		if isDescribe {
			resources, err = provider.Describe(ctx, parentID)
		} else {
			resources, err = provider.List(ctx)
		}
		if err != nil {
			return ErrorMsg{Err: err, ViewID: id}
		}
		return ResourcesLoadedMsg{Resources: resources, ViewID: id}
	}
}

func (v *ResourceListView) Update(msg tea.Msg) (View, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		v.width = msg.Width
		v.height = msg.Height
		v.resize()
		return v, nil

	case ResourcesLoadedMsg:
		if msg.ViewID != v.id {
			break
		}
		v.resources = msg.Resources
		v.applyFilter()
		v.loadState = loadStateLoaded

	case ErrorMsg:
		if msg.ViewID != v.id {
			break
		}
		v.err = msg.Err
		v.loadState = loadStateError

	case spinner.TickMsg:
		if v.loadState == loadStateLoading {
			var cmd tea.Cmd
			v.spin, cmd = v.spin.Update(msg)
			cmds = append(cmds, cmd)
		}

	case tea.KeyMsg:
		if v.filterMode {
			return v.handleFilterKey(msg, cmds)
		}
		return v.handleKey(msg, cmds)
	}

	return v, tea.Batch(cmds...)
}

func (v *ResourceListView) handleKey(msg tea.KeyMsg, cmds []tea.Cmd) (View, tea.Cmd) {
	switch {
	case key.Matches(msg, listKeys.Filter):
		v.filterMode = true
		v.filterInput.SetValue("")
		cmd := v.filterInput.Focus()
		return v, tea.Batch(append(cmds, cmd)...)

	case key.Matches(msg, listKeys.Refresh):
		v.loadState = loadStateLoading
		v.resources = nil
		v.filtered = nil
		v.syncTable()
		return v, tea.Batch(append(cmds, v.spin.Tick, v.loadCmd())...)

	case key.Matches(msg, listKeys.Enter):
		cmd := v.handleEnter()
		return v, tea.Batch(append(cmds, cmd)...)
	}

	// Delegate navigation to table
	var cmd tea.Cmd
	v.tbl, cmd = v.tbl.Update(msg)
	return v, tea.Batch(append(cmds, cmd)...)
}

func (v *ResourceListView) handleFilterKey(msg tea.KeyMsg, cmds []tea.Cmd) (View, tea.Cmd) {
	switch {
	case key.Matches(msg, globalKeys.Back), msg.Type == tea.KeyEnter:
		v.filterMode = false
		v.filterInput.Blur()
		if msg.Type == tea.KeyEsc {
			v.filterInput.SetValue("")
		}
		v.applyFilter()
		return v, tea.Batch(cmds...)
	}

	var cmd tea.Cmd
	v.filterInput, cmd = v.filterInput.Update(msg)
	cmds = append(cmds, cmd)
	v.applyFilter()
	return v, tea.Batch(cmds...)
}

func (v *ResourceListView) handleEnter() tea.Cmd {
	if v.loadState != loadStateLoaded || len(v.filtered) == 0 {
		return nil
	}
	cursor := v.tbl.Cursor()
	if cursor < 0 || cursor >= len(v.filtered) {
		return nil
	}
	selected := v.filtered[cursor]

	if selected.Children {
		child := NewDescribeListView(v.provider, v.client, selected.ID)
		return func() tea.Msg { return PushViewMsg{View: child} }
	}

	detail := NewResourceDetailView(selected)
	return func() tea.Msg { return PushViewMsg{View: detail} }
}

func (v *ResourceListView) applyFilter() {
	q := strings.ToLower(v.filterInput.Value())
	if q == "" {
		v.filtered = v.resources
	} else {
		v.filtered = nil
		for _, r := range v.resources {
			if strings.Contains(strings.ToLower(r.Name), q) ||
				strings.Contains(strings.ToLower(r.ID), q) {
				v.filtered = append(v.filtered, r)
			}
		}
	}
	v.syncTable()
}

func (v *ResourceListView) syncTable() {
	headers := v.provider.Headers()
	if v.isDescribe {
		if ch := v.provider.ChildHeaders(); len(ch) > 0 {
			headers = ch
		}
	}

	colWidth := 20
	if v.width > 0 && len(headers) > 0 {
		colWidth = max(12, (v.width-4)/len(headers))
	}

	cols := make([]table.Column, len(headers))
	for i, h := range headers {
		cols[i] = table.Column{Title: h, Width: colWidth}
	}

	rows := make([]table.Row, len(v.filtered))
	for i, r := range v.filtered {
		rows[i] = table.Row(r.Columns)
	}

	v.tbl.SetColumns(cols)
	v.tbl.SetRows(rows)
}

func (v *ResourceListView) resize() {
	contentHeight := v.height - 4 // breadcrumb + statusbar + table header + padding
	if contentHeight < 1 {
		contentHeight = 1
	}
	v.tbl.SetHeight(contentHeight)
	v.tbl.SetWidth(v.width)
	v.syncTable()
}

func (v *ResourceListView) View() string {
	switch v.loadState {
	case loadStateLoading:
		return fmt.Sprintf("\n  %s Loading %s...\n", v.spin.View(), v.provider.Name())
	case loadStateError:
		return errorStyle.Render(fmt.Sprintf("\n  Error: %v\n\n  Press ctrl+r to retry", v.err))
	case loadStateIdle:
		return mutedStyle.Render("\n  Initializing...")
	}

	var sb strings.Builder

	if v.filterMode || v.filterInput.Value() != "" {
		sb.WriteString("  " + mutedStyle.Render("/") + " " + v.filterInput.View() + "\n")
	}

	if len(v.filtered) == 0 {
		if v.filterInput.Value() != "" {
			sb.WriteString(mutedStyle.Render(fmt.Sprintf("  No results for %q", v.filterInput.Value())))
		} else {
			sb.WriteString(mutedStyle.Render(fmt.Sprintf("  No %s found", v.provider.Name())))
		}
		return sb.String()
	}

	sb.WriteString(v.tbl.View())
	return sb.String()
}
