package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/google/uuid"
)

var awsRegions = []struct {
	id   string
	name string
}{
	{"us-east-1", "US East (N. Virginia)"},
	{"us-east-2", "US East (Ohio)"},
	{"us-west-1", "US West (N. California)"},
	{"us-west-2", "US West (Oregon)"},
	{"af-south-1", "Africa (Cape Town)"},
	{"ap-east-1", "Asia Pacific (Hong Kong)"},
	{"ap-south-1", "Asia Pacific (Mumbai)"},
	{"ap-south-2", "Asia Pacific (Hyderabad)"},
	{"ap-southeast-1", "Asia Pacific (Singapore)"},
	{"ap-southeast-2", "Asia Pacific (Sydney)"},
	{"ap-southeast-3", "Asia Pacific (Jakarta)"},
	{"ap-southeast-4", "Asia Pacific (Melbourne)"},
	{"ap-northeast-1", "Asia Pacific (Tokyo)"},
	{"ap-northeast-2", "Asia Pacific (Seoul)"},
	{"ap-northeast-3", "Asia Pacific (Osaka)"},
	{"ca-central-1", "Canada (Central)"},
	{"ca-west-1", "Canada West (Calgary)"},
	{"eu-central-1", "Europe (Frankfurt)"},
	{"eu-central-2", "Europe (Zurich)"},
	{"eu-west-1", "Europe (Ireland)"},
	{"eu-west-2", "Europe (London)"},
	{"eu-west-3", "Europe (Paris)"},
	{"eu-south-1", "Europe (Milan)"},
	{"eu-south-2", "Europe (Spain)"},
	{"eu-north-1", "Europe (Stockholm)"},
	{"il-central-1", "Israel (Tel Aviv)"},
	{"me-south-1", "Middle East (Bahrain)"},
	{"me-central-1", "Middle East (UAE)"},
	{"mx-central-1", "Mexico (Central)"},
	{"sa-east-1", "South America (São Paulo)"},
}

// RegionSwitcherView is an overlay that lets the user pick an AWS region.
type RegionSwitcherView struct {
	id            string
	currentRegion string
	cursor        int
	width         int
	height        int
}

func NewRegionSwitcherView(currentRegion string) *RegionSwitcherView {
	cursor := 0
	for i, r := range awsRegions {
		if r.id == currentRegion {
			cursor = i
			break
		}
	}
	return &RegionSwitcherView{
		id:            uuid.New().String(),
		currentRegion: currentRegion,
		cursor:        cursor,
	}
}

func (v *RegionSwitcherView) ID() string    { return v.id }
func (v *RegionSwitcherView) Title() string { return "Region" }
func (v *RegionSwitcherView) Init() tea.Cmd { return nil }

func (v *RegionSwitcherView) Update(msg tea.Msg) (View, tea.Cmd) {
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
			if v.cursor < len(awsRegions)-1 {
				v.cursor++
			}
		case key.Matches(msg, listKeys.Enter):
			region := awsRegions[v.cursor].id
			return v, func() tea.Msg {
				return RegionChangedMsg{Region: region}
			}
		}
	}
	return v, nil
}

func (v *RegionSwitcherView) View() string {
	var sb strings.Builder
	sb.WriteString("\n")
	sb.WriteString(titleStyle.Render("  Select AWS Region") + "\n\n")

	for i, r := range awsRegions {
		cursor := "  "
		label := fmt.Sprintf("%s  %s", r.id, mutedStyle.Render("("+r.name+")"))
		if i == v.cursor {
			cursor = "> "
			label = tableSelectedStyle.Render(fmt.Sprintf("%s  %s", r.id, "("+r.name+")"))
		}
		sb.WriteString(fmt.Sprintf("  %s%s\n", cursor, label))
	}

	sb.WriteString("\n")
	sb.WriteString(mutedStyle.Render("  enter select  esc cancel"))
	return sb.String()
}
