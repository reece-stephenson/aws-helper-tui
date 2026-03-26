package ui

import (
	"context"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/bbdnet/aws-tui/internal/aws"
)

// ProviderFactory creates a fresh ResourceProvider (called each navigation).
type ProviderFactory func() aws.ResourceProvider

// RootModel is the single tea.Model for the entire application.
type RootModel struct {
	stack    navStack
	palette  Palette
	client   *aws.ClientFactory
	profiles []aws.Profile
	registry map[string]ProviderFactory

	showPalette bool

	width  int
	height int
}

// New creates the root model and pushes the initial service view.
func New(
	client *aws.ClientFactory,
	profiles []aws.Profile,
	registry map[string]ProviderFactory,
	initialService string,
) RootModel {
	m := RootModel{
		client:   client,
		profiles: profiles,
		registry: registry,
		palette:  newPalette(),
	}
	if factory, ok := registry[initialService]; ok {
		v := NewResourceListView(factory(), client)
		m.stack.push(v)
	}
	return m
}

func (m RootModel) Init() tea.Cmd {
	if v := m.stack.peek(); v != nil {
		return v.Init()
	}
	return nil
}

func (m RootModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	// ── Window resize ────────────────────────────────────────────────────────
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		if v := m.stack.peek(); v != nil {
			newV, cmd := v.Update(msg)
			m.stack.replaceTop(newV)
			cmds = append(cmds, cmd)
		}
		return m, tea.Batch(cmds...)

	// ── Navigation stack management ──────────────────────────────────────────
	case PushViewMsg:
		newV := msg.View
		if m.width > 0 {
			newV, _ = newV.Update(tea.WindowSizeMsg{Width: m.width, Height: m.height})
		}
		m.stack.push(newV)
		cmds = append(cmds, newV.Init())
		return m, tea.Batch(cmds...)

	case PopViewMsg:
		m.stack.pop()
		return m, nil

	// ── Profile switch ───────────────────────────────────────────────────────
	case ProfileChangedMsg:
		m.stack.pop() // pop ProfileSwitcherView
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_ = m.client.SwitchProfile(ctx, msg.Profile, msg.Region)
		// Stay on same service — reload by pushing a fresh list view
		if v := m.stack.peek(); v != nil {
			newV, cmd := v.Update(msg) // pass down so view can refresh
			m.stack.replaceTop(newV)
			cmds = append(cmds, cmd)
		}
		return m, tea.Batch(cmds...)

	// ── Region switch ────────────────────────────────────────────────────────
	case RegionChangedMsg:
		m.stack.pop() // pop RegionSwitcherView
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_ = m.client.SwitchProfile(ctx, m.client.Profile(), msg.Region)
		if v := m.stack.peek(); v != nil {
			newV, cmd := v.Update(msg)
			m.stack.replaceTop(newV)
			cmds = append(cmds, cmd)
		}
		return m, tea.Batch(cmds...)

	// ── Service navigation ───────────────────────────────────────────────────
	case NavigateMsg:
		m.showPalette = false
		if factory, ok := m.registry[msg.Service]; ok {
			m.stack.clear()
			var v View = NewResourceListView(factory(), m.client)
			if m.width > 0 {
				v, _ = v.Update(tea.WindowSizeMsg{Width: m.width, Height: m.height})
			}
			m.stack.push(v)
			cmds = append(cmds, v.Init())
		}
		return m, tea.Batch(cmds...)

	// ── Key handling ─────────────────────────────────────────────────────────
	case tea.KeyMsg:
		// Palette intercepts all keys when open
		if m.showPalette {
			newP, cmd, close := m.palette.Update(msg)
			m.palette = newP
			if close {
				m.showPalette = false
			}
			cmds = append(cmds, cmd)
			return m, tea.Batch(cmds...)
		}

		// If the active view is capturing input (e.g. filter mode), delegate
		// all keys to it directly — except quit which should always work.
		type inputCapture interface{ CapturesInput() bool }
		if v := m.stack.peek(); v != nil {
			if ic, ok := v.(inputCapture); ok && ic.CapturesInput() {
				if msg.Type == tea.KeyCtrlC {
					return m, tea.Quit
				}
				newV, cmd := v.Update(msg)
				m.stack.replaceTop(newV)
				return m, tea.Batch(append(cmds, cmd)...)
			}
		}

		switch {
		case key.Matches(msg, globalKeys.Quit):
			return m, tea.Quit

		case key.Matches(msg, globalKeys.Palette):
			m.showPalette = true
			cmd := m.palette.show()
			return m, cmd

		case key.Matches(msg, globalKeys.Profile):
			pv := NewProfileSwitcherView(m.profiles)
			if m.width > 0 {
				pv.Update(tea.WindowSizeMsg{Width: m.width, Height: m.height}) //nolint
			}
			m.stack.push(pv)
			return m, nil

		case key.Matches(msg, globalKeys.Region):
			rv := NewRegionSwitcherView(m.client.Region())
			if m.width > 0 {
				rv.Update(tea.WindowSizeMsg{Width: m.width, Height: m.height}) //nolint
			}
			m.stack.push(rv)
			return m, nil

		case key.Matches(msg, globalKeys.Back):
			// Let the active view consume Esc first (e.g. to exit filter mode).
			type escHandler interface{ HandlesEsc() bool }
			if v := m.stack.peek(); v != nil {
				if h, ok := v.(escHandler); ok && h.HandlesEsc() {
					newV, cmd := v.Update(msg)
					m.stack.replaceTop(newV)
					return m, tea.Batch(append(cmds, cmd)...)
				}
			}
			if m.stack.depth() > 1 {
				m.stack.pop()
			}
			return m, nil
		}

		// Delegate to active view
		if v := m.stack.peek(); v != nil {
			newV, cmd := v.Update(msg)
			m.stack.replaceTop(newV)
			cmds = append(cmds, cmd)
		}

	// ── Default: delegate to active view (spinner ticks, load results, etc.) ─
	default:
		if v := m.stack.peek(); v != nil {
			newV, cmd := v.Update(msg)
			m.stack.replaceTop(newV)
			cmds = append(cmds, cmd)
		}
	}

	return m, tea.Batch(cmds...)
}

func (m RootModel) View() string {
	// Breadcrumb
	titles := m.stack.titles()
	crumb := breadcrumbStyle.Render(strings.Join(titles, " › "))

	// Active view content
	var content string
	if v := m.stack.peek(); v != nil {
		content = v.View()
	}

	// Status bar
	sb := statusBar{
		profile: m.client.Profile(),
		region:  m.client.Region(),
		width:   m.width,
	}

	screen := crumb + "\n" + content

	// Palette overlay: render just above status bar
	if m.showPalette {
		paletteView := m.palette.View()
		lines := strings.Split(screen, "\n")
		// Append palette at the end of content, before status bar
		lines = append(lines, paletteView)
		screen = strings.Join(lines, "\n")
	}

	return screen + "\n" + sb.View()
}
