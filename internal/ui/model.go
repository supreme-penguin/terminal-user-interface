// Package ui contains the Bubble Tea model, views and styling for the app.
package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"terminal-user-interface/internal/tailscale"
)

// Model is the root Bubble Tea model. It owns the tabs and the global keys.
type Model struct {
	width, height int
	tabs          []tab
	active        int
	keys          keyMap
	help          help.Model
	showFullHelp  bool
}

// New returns the initial model for the given Tailscale client.
func New(client *tailscale.Client) Model {
	return Model{
		tabs: []tab{newDashboard(client)},
		keys: newKeyMap(),
		help: help.New(),
	}
}

// Init starts every tab (first fetches and polling timers).
func (m Model) Init() tea.Cmd {
	cmds := make([]tea.Cmd, 0, len(m.tabs))
	for _, t := range m.tabs {
		cmds = append(cmds, t.init())
	}
	return tea.Batch(cmds...)
}

// Update handles messages and returns the next model state.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.help.Width = msg.Width
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	// Non-key messages (poll ticks, async results) go to every tab; each tab
	// ignores the ones it does not own.
	tabs := make([]tab, len(m.tabs))
	cmds := make([]tea.Cmd, len(m.tabs))
	for i, t := range m.tabs {
		tabs[i], cmds[i] = t.update(msg)
	}
	m.tabs = tabs
	return m, tea.Batch(cmds...)
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Quit):
		return m, tea.Quit
	case key.Matches(msg, m.keys.Help):
		m.showFullHelp = !m.showFullHelp
	case key.Matches(msg, m.keys.NextTab):
		m.active = (m.active + 1) % len(m.tabs)
	case key.Matches(msg, m.keys.PrevTab):
		m.active = (m.active - 1 + len(m.tabs)) % len(m.tabs)
	case key.Matches(msg, m.keys.Refresh):
		return m, m.tabs[m.active].refresh()
	}
	return m, nil
}

// View renders the whole screen: title, tab bar, body box, and footer.
func (m Model) View() string {
	if m.width == 0 {
		return "loading…"
	}

	// The box has its own border and padding, so the content is narrower.
	bodyWidth := m.width - 12
	if bodyWidth < 20 {
		bodyWidth = 20
	}

	content := lipgloss.JoinVertical(lipgloss.Left,
		styles.Title.Render("Tailscale"),
		"",
		m.tabBarView(),
		"",
		styles.Box.Render(m.tabs[m.active].view(bodyWidth)),
		"",
		m.footerView(),
	)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
}

func (m Model) tabBarView() string {
	parts := make([]string, 0, len(m.tabs))
	for i, t := range m.tabs {
		if i == m.active {
			parts = append(parts, styles.TabActive.Render(t.title()))
		} else {
			parts = append(parts, styles.TabInactive.Render(t.title()))
		}
	}
	return strings.Join(parts, " ")
}

func (m Model) footerView() string {
	m.help.ShowAll = m.showFullHelp
	return m.help.View(m.keys)
}
