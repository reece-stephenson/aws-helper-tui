package ui

import (
	"fmt"
	"strings"
)

type statusBar struct {
	profile string
	region  string
	width   int
}

func (sb statusBar) View() string {
	left := fmt.Sprintf(" %s  %s ",
		helpKeyStyle.Render(sb.profile),
		mutedStyle.Render(sb.region),
	)

	hints := []string{
		helpKeyStyle.Render("↑/k") + helpDescStyle.Render(" up"),
		helpKeyStyle.Render("↓/j") + helpDescStyle.Render(" down"),
		helpKeyStyle.Render("enter") + helpDescStyle.Render(" select"),
		helpKeyStyle.Render("/") + helpDescStyle.Render(" filter"),
		helpKeyStyle.Render(":") + helpDescStyle.Render(" cmd"),
		helpKeyStyle.Render("p") + helpDescStyle.Render(" profile"),
		helpKeyStyle.Render("r") + helpDescStyle.Render(" region"),
		helpKeyStyle.Render("esc") + helpDescStyle.Render(" back"),
		helpKeyStyle.Render("q") + helpDescStyle.Render(" quit"),
	}
	right := " " + strings.Join(hints, "  ") + " "

	// Pad between left and right
	visLeft := len(stripAnsi(left))
	visRight := len(stripAnsi(right))
	pad := sb.width - visLeft - visRight
	if pad < 0 {
		pad = 0
	}

	return statusBarStyle.Width(sb.width).Render(left + strings.Repeat(" ", pad) + right)
}

// stripAnsi removes ANSI escape codes for length calculation.
func stripAnsi(s string) string {
	var out strings.Builder
	inEsc := false
	for _, r := range s {
		if r == '\x1b' {
			inEsc = true
			continue
		}
		if inEsc {
			if r == 'm' {
				inEsc = false
			}
			continue
		}
		out.WriteRune(r)
	}
	return out.String()
}
