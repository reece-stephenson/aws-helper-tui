package ui

import "github.com/charmbracelet/lipgloss"

var (
	colorPrimary   = lipgloss.Color("#7DCFFF")
	colorSecondary = lipgloss.Color("#BB9AF7")
	colorMuted     = lipgloss.Color("#565F89")
	colorError     = lipgloss.Color("#F7768E")
	colorSuccess   = lipgloss.Color("#9ECE6A")
	colorWarning   = lipgloss.Color("#E0AF68")
	colorBg        = lipgloss.Color("#1a1b26")
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(colorPrimary)

	breadcrumbStyle = lipgloss.NewStyle().
			Foreground(colorMuted).
			Padding(0, 1)

	errorStyle   = lipgloss.NewStyle().Foreground(colorError)
	successStyle = lipgloss.NewStyle().Foreground(colorSuccess)
	warningStyle = lipgloss.NewStyle().Foreground(colorWarning)
	mutedStyle   = lipgloss.NewStyle().Foreground(colorMuted)

	tableHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorPrimary).
				Padding(0, 1)

	tableSelectedStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorSecondary).
				Padding(0, 1)

	tableCellStyle = lipgloss.NewStyle().Padding(0, 1)

	statusBarStyle = lipgloss.NewStyle().
			Background(colorBg).
			Foreground(colorMuted)

	paletteStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorPrimary).
			Padding(0, 1)

	helpKeyStyle  = lipgloss.NewStyle().Foreground(colorPrimary)
	helpDescStyle = lipgloss.NewStyle().Foreground(colorMuted)
)

func stateStyle(state string) lipgloss.Style {
	switch state {
	case "running", "active", "available", "ACTIVE":
		return successStyle
	case "stopped", "failed", "error", "FAILED", "terminated":
		return errorStyle
	case "pending", "starting", "stopping", "CREATING", "UPDATING", "shutting-down":
		return warningStyle
	default:
		return mutedStyle
	}
}

// colorState colorizes a state string inline.
func colorState(state string) string {
	return stateStyle(state).Render(state)
}
