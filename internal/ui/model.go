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
	modal         *modal   // non-nil while a confirmation is open
	palette       *palette // non-nil while the action search is open
	keys          keyMap
	help          help.Model
	showFullHelp  bool
	toasts        []toast
	bodyW, bodyH  int // last size sent to the tabs
}

// New returns the initial model for the given Tailscale client.
func New(client *tailscale.Client) Model {
	keys := newKeyMap()
	return Model{
		client: client,
		tabs: []tab{
			newDashboard(client, keys),
			newPeers(client, keys),
			newExitNodes(client, keys),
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
	next, cmd := m.route(msg)
	return next.resizeTabs(), cmd
}

// resizeTabs passes the body size to the tabs when it has changed, which
// happens on a window resize and when the full help opens or closes.
func (m Model) resizeTabs() Model {
	w, h := m.bodySize()
	if m.width == 0 || (w == m.bodyW && h == m.bodyH) {
		return m
	}
	m.bodyW, m.bodyH = w, h
	tabs := make([]tab, len(m.tabs))
	for i, t := range m.tabs {
		tabs[i] = t.resize(w, h)
	}
	m.tabs = tabs
	return m
}

func (m Model) route(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.help.Width = msg.Width
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)

	case tea.MouseMsg:
		if m.modal != nil || m.palette != nil {
			return m, nil
		}
		return m.toActive(msg)

	case toastMsg:
		m.toasts = addToast(m.toasts, msg, time.Now())
		return m, nil

	case pollMsg:
		m.toasts = liveToasts(m.toasts, time.Now())
		return m, tea.Batch(m.fetchStatus(), pollAfter())

	case openModalMsg:
		m.modal = msg.m.ready()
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
func (m Model) broadcast(msg tea.Msg) (Model, tea.Cmd) {
	tabs := make([]tab, len(m.tabs))
	cmds := make([]tea.Cmd, len(m.tabs))
	for i, t := range m.tabs {
		tabs[i], cmds[i] = t.update(msg)
	}
	m.tabs = tabs
	return m, tea.Batch(cmds...)
}

// toActive sends a message to the active tab only.
func (m Model) toActive(msg tea.Msg) (Model, tea.Cmd) {
	tabs := make([]tab, len(m.tabs))
	copy(tabs, m.tabs)
	t, cmd := tabs[m.active].update(msg)
	tabs[m.active] = t
	m.tabs = tabs
	return m, cmd
}

func (m Model) handleKey(msg tea.KeyMsg) (Model, tea.Cmd) {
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

	if m.palette != nil {
		var chosen *paletteItem
		m.palette, chosen = m.palette.handleKey(msg, m.keys)
		if chosen != nil {
			return m.choose(*chosen)
		}
		return m, nil
	}
	// ctrl+p works everywhere; ":" is typed when a text field has focus.
	if key.Matches(msg, m.keys.Palette) && (msg.Type != tea.KeyRunes || !m.tabs[m.active].capturing()) {
		m.palette = newPalette(m.paletteItems())
		return m, nil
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
		case key.Matches(msg, m.keys.TabNumber):
			i := (int(msg.String()[0]-'0') + 9) % 10 // "1" -> 0, "0" -> 9
			if i < len(m.tabs) {
				m.active = i
			}
			return m, nil
		case msg.Type == tea.KeyEsc:
			m.toasts = nil // the active tab still gets the key
		}
	}

	// Everything else goes to the active tab.
	return m.toActive(msg)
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

// chrome is the number of rows around the body box: the title, the tab bar, a
// blank line after each, the status bar, and the footer.
func (m Model) chrome() int { return 5 + lipgloss.Height(m.footerView()) }

// boxHeight is the outer height of the body box. A tiny terminal keeps a
// usable box and lets the window clip.
func (m Model) boxHeight() int { return max(m.height-m.chrome(), 5) }

// bodySize is the space inside the box: its border takes one cell on every
// side, and its padding two columns and one row.
func (m Model) bodySize() (width, height int) {
	return max(m.width-6, 10), m.boxHeight() - 4
}

// View renders the whole screen. The title, tab bar, status bar and footer
// span the window; the body box takes every remaining row and column. Dialogs
// and toasts are drawn over that.
func (m Model) View() string {
	if m.width == 0 {
		return "loading…"
	}

	w, h := m.bodySize()
	box := styles.Box.
		Width(m.width - 2). // Lip Gloss sizes include padding, not the border
		Render(fit(m.tabs[m.active].view(m.snap), w, h))

	screen := lipgloss.JoinVertical(lipgloss.Left,
		styles.Title.Width(m.width).Render("Tailscale"),
		"",
		m.tabBarView(),
		"",
		box,
		m.statusBarView(),
		fitWidth(m.footerView(), m.width),
	)

	dialog := ""
	if m.modal != nil {
		dialog = m.modal.view(m.width-4, m.height-2)
	} else if m.palette != nil {
		dialog = m.palette.view(m.width-4, m.height-2)
	}
	if dialog != "" {
		screen = overlay(dim(screen), dialog,
			(m.width-lipgloss.Width(dialog))/2, (m.height-lipgloss.Height(dialog))/2)
	}
	if live := liveToasts(m.toasts, time.Now()); len(live) > 0 {
		cards := toastsView(live, m.width)
		bottom := m.height - lipgloss.Height(m.footerView()) - 1 // above the status bar
		screen = overlay(screen, cards,
			m.width-lipgloss.Width(cards)-1, bottom-lipgloss.Height(cards))
	}
	return screen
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
		label := fmt.Sprintf("%d %s", (i+1)%10, t.title())
		if i == m.active {
			labels[i] = styles.TabActive.Render(label)
		} else {
			labels[i] = styles.TabInactive.Render(label)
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
	active := m.tabs[m.active]
	h := helpKeys{global: m.keys, extra: active.help(), typing: active.capturing()}
	if t, ok := active.(typingHelper); ok {
		h.typingKeys = t.typingHelp()
	}
	return m.help.View(h)
}

// helpKeys merges the global bindings with the active tab's bindings. While
// a field takes text, it lists only the keys that still act as keys.
type helpKeys struct {
	global keyMap
	extra  []key.Binding
	typing bool

	typingKeys []key.Binding // replaces the keys of a plain text field
}

// ShortHelp puts the tab's own keys before the less urgent global ones,
// because a narrow window cuts the end of the line.
func (h helpKeys) ShortHelp() []key.Binding {
	k := h.global
	if h.typing && h.typingKeys != nil {
		return append(append([]key.Binding{}, h.typingKeys...), k.Tabs)
	}
	if h.typing {
		return []key.Binding{k.Accept, k.Leave, k.Tabs}
	}
	out := []key.Binding{k.Tabs, k.Help, k.Palette}
	out = append(out, h.extra...)
	return append(out, k.Refresh, k.Quit)
}

func (h helpKeys) FullHelp() [][]key.Binding {
	groups := h.global.FullHelp()
	if len(h.extra) > 0 {
		groups = append(groups, h.extra)
	}
	return groups
}
