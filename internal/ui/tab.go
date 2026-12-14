package ui

import tea "github.com/charmbracelet/bubbletea"

// tab is one top-level screen. The root Model owns the tabs and routes
// messages to them; each tab handles only the messages it understands.
type tab interface {
	// title is the label shown in the tab bar.
	title() string
	// init returns startup commands (first fetch, polling).
	init() tea.Cmd
	// refresh re-fetches data on demand (the "r" key).
	refresh() tea.Cmd
	// update handles any message, including ones meant for other tabs.
	update(msg tea.Msg) (tab, tea.Cmd)
	// view renders the tab body for the given content width.
	view(width int) string
}
