// Package ui contains the Bubble Tea model, views and styling for the app.
package ui

import (
	"context"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"terminal-user-interface/internal/tailscale"
)

// pollInterval is how often the root model refreshes status for every tab.
const pollInterval = 3 * time.Second

type pollMsg time.Time

type statusMsg struct {
	status tailscale.Status
	err    error
}

// Model is the root Bubble Tea model. It owns the status poll, the tabs,
// and the global keys.
type Model struct {
	width, height int
	client        *tailscale.Client
	snap          snapshot
	tabs          []tab
	active        int
	modal         *modal // non-nil while a confirmation is open
	keys          keyMap
	help          help.Model
	showFullHelp  bool
}

// New returns the initial model for the given Tailscale client.
func New(client *tailscale.Client) Model {
	keys := newKeyMap()
	return Model{
		client: client,
		tabs: []tab{
			newDashboard(),
			newPeers(client, keys),
			newExitNodes(),
			newDiagnostics(client, keys),
			newPrefs(client, keys),
			newFiles(client, keys),
			newAccounts(client, keys),
			newServe(client, keys),
			newDrive(client, keys),
			newCommands(client, keys),
		},
		keys: keys,
		help: help.New(),
	}
}

// Init starts the first status fetch and the polling timer.
func (m Model) Init() tea.Cmd {
	return tea.Batch(m.fetchStatus(), pollAfter())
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

	case pollMsg:
		return m, tea.Batch(m.fetchStatus(), pollAfter())

	case openModalMsg:
		m.modal = msg.m
		return m, nil

	case statusMsg:
		m.snap.loaded = true
		m.snap.err = msg.err
		if msg.err == nil {
			m.snap.status = msg.status
			m.snap.updated = time.Now()
		}
		return m.broadcast(msg)
	}

	return m.broadcast(msg)
}

// broadcast sends a non-key message to every tab.
func (m Model) broadcast(msg tea.Msg) (tea.Model, tea.Cmd) {
	tabs := make([]tab, len(m.tabs))
	cmds := make([]tea.Cmd, len(m.tabs))
	for i, t := range m.tabs {
		tabs[i], cmds[i] = t.update(msg)
	}
	m.tabs = tabs
	return m, tea.Batch(cmds...)
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// A modal takes every key until it is answered; ctrl+c still quits.
	if m.modal != nil {
		switch {
		case msg.String() == "ctrl+c":
			return m, tea.Quit
		case key.Matches(msg, m.keys.Yes):
			onYes := m.modal.onYes
			m.modal = nil
			return m, onYes()
		case key.Matches(msg, m.keys.No):
			m.modal = nil
		}
		return m, nil
	}

	// ctrl+c always quits. Other global keys are skipped while the active tab
	// is taking text, so typing "q" or "?" in a field does not quit or open help.
	if msg.String() == "ctrl+c" {
		return m, tea.Quit
	}
	if !m.tabs[m.active].capturing() {
		switch {
		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit
		case key.Matches(msg, m.keys.Help):
			m.showFullHelp = !m.showFullHelp
			return m, nil
		case key.Matches(msg, m.keys.NextTab):
			m.active = (m.active + 1) % len(m.tabs)
			return m, nil
		case key.Matches(msg, m.keys.PrevTab):
			m.active = (m.active - 1 + len(m.tabs)) % len(m.tabs)
			return m, nil
		case key.Matches(msg, m.keys.Refresh):
			return m, m.fetchStatus()
		}
	}

	// Everything else goes to the active tab.
	tabs := make([]tab, len(m.tabs))
	copy(tabs, m.tabs)
	t, cmd := tabs[m.active].update(msg)
	tabs[m.active] = t
	m.tabs = tabs
	return m, cmd
}

// fetchStatus runs `tailscale status` in the background; the result arrives as a statusMsg.
func (m Model) fetchStatus() tea.Cmd {
	client := m.client
	return func() tea.Msg {
		s, err := client.Status(context.Background())
		return statusMsg{status: s, err: err}
	}
}

func pollAfter() tea.Cmd {
	return tea.Tick(pollInterval, func(t time.Time) tea.Msg { return pollMsg(t) })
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

	body := m.tabs[m.active].view(bodyWidth, m.snap)
	if m.modal != nil {
		body = m.modal.view()
	}

	content := lipgloss.JoinVertical(lipgloss.Left,
		styles.Title.Render("Tailscale"),
		"",
		m.tabBarView(),
		"",
		styles.Box.Render(body),
		"",
		m.footerView(),
	)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
}

// tabBarView draws as many tabs as fit, centred on the active one. Markers
// show when there are tabs off either side.
func (m Model) tabBarView() string {
	labels := make([]string, len(m.tabs))
	widths := make([]int, len(m.tabs))
	for i, t := range m.tabs {
		if i == m.active {
			labels[i] = styles.TabActive.Render(t.title())
		} else {
			labels[i] = styles.TabInactive.Render(t.title())
		}
		widths[i] = lipgloss.Width(labels[i])
	}

	budget := m.width - 6 // room for the "‹" and "›" markers
	start, end := m.active, m.active+1
	used := widths[m.active]
	for {
		grew := false
		if start > 0 && used+widths[start-1] <= budget {
			start--
			used += widths[start]
			grew = true
		}
		if end < len(m.tabs) && used+widths[end] <= budget {
			used += widths[end]
			end++
			grew = true
		}
		if !grew {
			break
		}
	}

	var b strings.Builder
	if start > 0 {
		b.WriteString(styles.Subtitle.Render("‹ "))
	}
	b.WriteString(strings.Join(labels[start:end], " "))
	if end < len(m.tabs) {
		b.WriteString(styles.Subtitle.Render(" ›"))
	}
	return b.String()
}

func (m Model) footerView() string {
	m.help.ShowAll = m.showFullHelp
	return m.help.View(helpKeys{global: m.keys, extra: m.tabs[m.active].help()})
}

// helpKeys merges the global bindings with the active tab's bindings.
type helpKeys struct {
	global keyMap
	extra  []key.Binding
}

func (h helpKeys) ShortHelp() []key.Binding {
	return append(h.global.ShortHelp(), h.extra...)
}

func (h helpKeys) FullHelp() [][]key.Binding {
	groups := h.global.FullHelp()
	if len(h.extra) > 0 {
		groups = append(groups, h.extra)
	}
	return groups
}
