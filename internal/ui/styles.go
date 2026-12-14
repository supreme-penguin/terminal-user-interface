package ui

import "github.com/charmbracelet/lipgloss"

// Palette uses AdaptiveColor so the UI reads well on light and dark terminals.
var (
	colorPrimary = lipgloss.AdaptiveColor{Light: "#5A56E0", Dark: "#7D78FF"}
	colorAccent  = lipgloss.AdaptiveColor{Light: "#EE6FF8", Dark: "#F46DFF"}
	colorMuted   = lipgloss.AdaptiveColor{Light: "#9B9B9B", Dark: "#5C5C5C"}
	colorText    = lipgloss.AdaptiveColor{Light: "#1A1A1A", Dark: "#EEEEEE"}
)

var styles = struct {
	Title    lipgloss.Style
	Subtitle lipgloss.Style
	Item     lipgloss.Style
	Selected lipgloss.Style
	Desc     lipgloss.Style
	Body     lipgloss.Style
	Help     lipgloss.Style
	Status   lipgloss.Style
	Box      lipgloss.Style
}{
	Title: lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(colorPrimary).
		Padding(0, 1),
	Subtitle: lipgloss.NewStyle().Foreground(colorMuted),
	Item:     lipgloss.NewStyle().Foreground(colorText).PaddingLeft(2),
	Selected: lipgloss.NewStyle().
		Bold(true).
		Foreground(colorAccent).
		PaddingLeft(0),
	Desc:   lipgloss.NewStyle().Foreground(colorMuted).PaddingLeft(4),
	Body:   lipgloss.NewStyle().Foreground(colorText),
	Help:   lipgloss.NewStyle().Foreground(colorMuted),
	Status: lipgloss.NewStyle().Foreground(colorPrimary).Italic(true),
	Box: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorPrimary).
		Padding(1, 2),
}
