package ui

import "github.com/charmbracelet/lipgloss"

// Palette uses AdaptiveColor so the UI reads well on light and dark terminals.
var (
	colorPrimary = lipgloss.AdaptiveColor{Light: "#5A56E0", Dark: "#7D78FF"}
	colorAccent  = lipgloss.AdaptiveColor{Light: "#EE6FF8", Dark: "#F46DFF"}
	colorMuted   = lipgloss.AdaptiveColor{Light: "#9B9B9B", Dark: "#5C5C5C"}
	colorText    = lipgloss.AdaptiveColor{Light: "#1A1A1A", Dark: "#EEEEEE"}
	colorGood    = lipgloss.AdaptiveColor{Light: "#1E7D32", Dark: "#6BCB77"}
	colorWarn    = lipgloss.AdaptiveColor{Light: "#A15C00", Dark: "#FFB84D"}
	colorBad     = lipgloss.AdaptiveColor{Light: "#B3261E", Dark: "#FF6B6B"}
)

var styles = struct {
	Title       lipgloss.Style
	Subtitle    lipgloss.Style
	Item        lipgloss.Style
	Selected    lipgloss.Style
	Desc        lipgloss.Style
	Body        lipgloss.Style
	Help        lipgloss.Style
	Status      lipgloss.Style
	Box         lipgloss.Style
	TabActive   lipgloss.Style
	TabInactive lipgloss.Style
	Label       lipgloss.Style
	Value       lipgloss.Style
	Good        lipgloss.Style
	Warn        lipgloss.Style
	Bad         lipgloss.Style
	Divider     lipgloss.Style
	Dialog      lipgloss.Style
	ToastGood   lipgloss.Style
	ToastBad    lipgloss.Style

	Button        lipgloss.Style
	ButtonFocused lipgloss.Style
	ButtonDanger  lipgloss.Style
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
	TabActive: lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(colorAccent).
		Padding(0, 1),
	TabInactive: lipgloss.NewStyle().
		Foreground(colorMuted).
		Padding(0, 1),
	Label: lipgloss.NewStyle().Foreground(colorMuted),
	Value: lipgloss.NewStyle().Foreground(colorText),
	Good:  lipgloss.NewStyle().Bold(true).Foreground(colorGood),
	Warn:  lipgloss.NewStyle().Bold(true).Foreground(colorWarn),
	Bad:   lipgloss.NewStyle().Bold(true).Foreground(colorBad),

	Button:        lipgloss.NewStyle().Foreground(colorText),
	ButtonFocused: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Background(colorPrimary),
	ButtonDanger:  lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#B3261E")),

	Divider: lipgloss.NewStyle().Foreground(colorMuted),
	Dialog: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorWarn).
		Padding(1, 2),
	ToastGood: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorGood).
		Foreground(colorText).
		Padding(0, 1),
	ToastBad: lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorBad).
		Foreground(colorText).
		Padding(0, 1),
}
