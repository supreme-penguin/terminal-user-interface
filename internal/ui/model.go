// Package ui contains the Bubble Tea model, views and styling for the app.
package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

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
		recovered := m.snap.err != nil && msg.err == nil
		m.snap.loaded = true
		m.snap.err = msg.err
		if msg.err == nil {
			m.snap.status = msg.status
			m.snap.updated = time.Now()
		}
		next, cmd := m.broadcast(msg)
		if recovered {
			cmd = tea.Batch(cmd, refreshAll)
		}
		return next, cmd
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
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		var cmd tea.Cmd
		m.modal, cmd = m.modal.handleKey(msg, m.keys)
		return m, cmd
	}

	// ctrl+c always quits.
	if msg.String() == "ctrl+c" {
		return m, tea.Quit
	}

	// tab and shift+tab switch tabs even while a text field has focus, so
	// the user can always leave one. Other global keys are skipped while the
	// active tab is taking text, so typing "q" or "?" does not quit or open help.
	switch {
	case key.Matches(msg, m.keys.NextTab):
		m.active = (m.active + 1) % len(m.tabs)
		return m, nil
	case key.Matches(msg, m.keys.PrevTab):
		m.active = (m.active - 1 + len(m.tabs)) % len(m.tabs)
		return m, nil
	}
	if !m.tabs[m.active].capturing() {
		switch {
		case key.Matches(msg, m.keys.Quit):
			return m, m.quit()
		case key.Matches(msg, m.keys.Help):
			m.showFullHelp = !m.showFullHelp
			return m, nil
		case key.Matches(msg, m.keys.Refresh):
			return m, tea.Batch(m.fetchStatus(), refreshAll)
		case key.Matches(msg, m.keys.NextTabAlt):
			m.active = (m.active + 1) % len(m.tabs)
			return m, nil
		case key.Matches(msg, m.keys.PrevTabAlt):
			m.active = (m.active - 1 + len(m.tabs)) % len(m.tabs)
			return m, nil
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

// pending counts changes the user has staged but not applied, over all tabs.
func (m Model) pending() int {
	n := 0
	for _, t := range m.tabs {
		if p, ok := t.(pender); ok {
			n += p.pending()
		}
	}
	return n
}

// quit exits, asking first if that would drop unapplied changes.
func (m Model) quit() tea.Cmd {
	n := m.pending()
	if n == 0 {
		return tea.Quit
	}
	return openModal(&modal{
		title:  fmt.Sprintf("Quit without applying %s?", plural(n, "change")),
		lines:  []string{"The changes staged in Preferences will be lost."},
		danger: true,
		onYes:  func() tea.Cmd { return tea.Quit },
	})
}

// plural formats a count with its noun, for example "1 change" or "3 files".
func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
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

// View renders the whole screen. The title, tab bar and footer span the
// window; the body box takes every remaining row and column.
func (m Model) View() string {
	if m.width == 0 {
		return "loading…"
	}

	header := styles.Title.Width(m.width).Render("Tailscale")
	tabs := m.tabBarView()
	footer := fitWidth(m.footerView(), m.width)

	// Rows used by everything except the box: header, tabs, footer, and the
	// three blank separator lines (after header, after tabs, after the box).
	fixed := lipgloss.Height(header) + lipgloss.Height(tabs) + lipgloss.Height(footer) + 3
	boxOuterH := m.height - fixed
	if boxOuterH < 4 {
		boxOuterH = 4 // tiny terminal: keep a usable box, let the window clip
	}

	// Box frame: border (1 cell each side) and padding (2 cells each side,
	// 1 row top and bottom). Lip Gloss sizes include padding, not the border.
	boxInnerW := m.width - 2
	boxInnerH := boxOuterH - 2
	bodyWidth := boxInnerW - 4
	if bodyWidth < 10 {
		bodyWidth = 10
	}

	body := m.tabs[m.active].view(bodyWidth, m.snap)
	if m.modal != nil {
		body = m.modal.view()
	}

	box := styles.Box.
		Width(boxInnerW).
		Height(boxInnerH).
		MaxHeight(boxOuterH).
		Render(body)

	return lipgloss.JoinVertical(lipgloss.Left,
		header,
		"",
		tabs,
		"",
		box,
		"",
		footer,
	)
}

// fitWidth cuts every line of s to at most width cells, keeping ANSI styling intact.
func fitWidth(s string, width int) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = ansi.Truncate(l, width, "")
	}
	return strings.Join(lines, "\n")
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

	// The budget leaves room for the "‹ " and " ›" markers (4 cells). Each
	// extra tab costs its width plus one separator space.
	budget := m.width - 4
	start, end := m.active, m.active+1
	used := widths[m.active]
	for {
		grew := false
		if start > 0 && used+widths[start-1]+1 <= budget {
			start--
			used += widths[start] + 1
			grew = true
		}
		if end < len(m.tabs) && used+widths[end]+1 <= budget {
			used += widths[end] + 1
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
