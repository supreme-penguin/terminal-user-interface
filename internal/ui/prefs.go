package ui

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"terminal-user-interface/internal/tailscale"
)

type rowKind int

const (
	rowBool rowKind = iota
	rowEnum
	rowText
)

// option is one choice in an enum row. value is what `tailscale set` gets.
type option struct{ label, value string }

// prefRow describes one editable preference.
type prefRow struct {
	label string
	desc  string // one line shown while the row is selected
	flag  string // name accepted by `tailscale set`
	kind  rowKind
	opts  []option
}

// prefsMsg carries the result of `tailscale get --json`.
type prefsMsg struct {
	prefs tailscale.Prefs
	err   error
}

// actionMsg carries the outcome of a state-changing command.
type actionMsg struct {
	op      string // "apply", "up", "down", or "logout"
	err     error
	changes []tailscale.Change // apply only
	risk    string             // accept-risk type used for this attempt, if any
}

// prefsTab edits preferences. Changes are staged, shown as a diff, and only
// sent to the CLI after the user confirms.
type prefsTab struct {
	client *tailscale.Client
	keys   keyMap

	loaded   bool
	fetching bool
	err      error // why the last read failed, if it did
	prefs    tailscale.Prefs
	exits    []option // "(none)" plus machines offering to be exit nodes

	staged  map[string]string // flag -> new value, only for values that differ
	focus   focusGroup        // one control per row
	editing bool
	input   textinput.Model
	result  string // outcome of the last action, shown under the list
}

func newPrefs(client *tailscale.Client, keys keyMap) prefsTab {
	in := newInput()
	in.CharLimit = 63 // DNS label limit
	p := prefsTab{client: client, keys: keys, staged: map[string]string{}, input: in}
	p.focus = newFocusGroup(len(p.rows()), 0)
	return p
}

// title carries the number of unapplied changes, so they are visible from
// every other tab.
func (p prefsTab) title() string {
	if n := p.pending(); n > 0 {
		return fmt.Sprintf("Preferences (%d)", n)
	}
	return "Preferences"
}

func (p prefsTab) pending() int { return len(p.staged) }

func (p prefsTab) help() []key.Binding {
	return []key.Binding{p.keys.Edit, p.keys.Apply, p.keys.Discard, p.keys.Connect, p.keys.Disconnect, p.keys.Logout, p.keys.Move}
}

func (p prefsTab) capturing() bool { return p.editing }

// rows returns the editable preferences in display order.
func (p prefsTab) rows() []prefRow {
	return []prefRow{
		{label: "Accept DNS", flag: "accept-dns", kind: rowBool,
			desc: "Use the DNS servers and names set by your tailnet admin."},
		{label: "Accept routes", flag: "accept-routes", kind: rowBool,
			desc: "Reach networks that other machines share through subnet routes."},
		{label: "Shields up", flag: "shields-up", kind: rowBool,
			desc: "Block every incoming connection from the tailnet."},
		{label: "SSH server", flag: "ssh", kind: rowBool,
			desc: "Let tailnet members SSH into this machine, as your ACLs allow."},
		{label: "Auto update", flag: "auto-update", kind: rowBool,
			desc: "Install new Tailscale versions automatically."},
		{label: "Exit node", flag: "exit-node", kind: rowEnum, opts: p.exits,
			desc: "Send all internet traffic through another machine on your tailnet."},
		{label: "Netfilter", flag: "netfilter-mode", kind: rowEnum, opts: []option{
			{"on", "on"}, {"nodivert", "nodivert"}, {"off", "off"},
		}, desc: "How much of the Linux firewall Tailscale manages. Keep it on unless you manage it yourself."},
		{label: "Hostname", flag: "hostname", kind: rowText,
			desc: "The name other machines see. Empty uses the system host name."},
	}
}

// prefValues flattens the current preferences to flag -> string value.
func prefValues(pr tailscale.Prefs) map[string]string {
	b := func(v bool) string {
		if v {
			return "true"
		}
		return "false"
	}
	return map[string]string{
		"accept-dns":     b(pr.AcceptDNS),
		"accept-routes":  b(pr.AcceptRoutes),
		"shields-up":     b(pr.ShieldsUp),
		"ssh":            b(pr.SSH),
		"auto-update":    b(pr.AutoUpdate),
		"exit-node":      pr.ExitNode,
		"netfilter-mode": pr.NetfilterMode,
		"hostname":       pr.Hostname,
	}
}

// value returns the staged value if there is one, else the current one.
func (p prefsTab) value(flag string) string {
	if v, ok := p.staged[flag]; ok {
		return v
	}
	return prefValues(p.prefs)[flag]
}

// stage records a new value, or removes the staged entry if it matches the current one.
func (p *prefsTab) stage(flag, value string) {
	next := make(map[string]string, len(p.staged)+1)
	for k, v := range p.staged {
		next[k] = v
	}
	if value == prefValues(p.prefs)[flag] {
		delete(next, flag)
	} else {
		next[flag] = value
	}
	p.staged = next
}

// changes returns the staged values in display order.
func (p prefsTab) changes() []tailscale.Change {
	var out []tailscale.Change
	for _, r := range p.rows() {
		if v, ok := p.staged[r.flag]; ok {
			out = append(out, tailscale.Change{Flag: r.flag, Value: v})
		}
	}
	return out
}

func (p prefsTab) update(msg tea.Msg) (tab, tea.Cmd) {
	switch msg := msg.(type) {
	case statusMsg:
		if msg.err == nil {
			p.exits = exitOptions(msg.status)
		}
		if !p.loaded && !p.fetching {
			p.fetching = true
			return p, p.fetchPrefs()
		}
		return p, nil

	case refreshMsg:
		if p.fetching {
			return p, nil
		}
		p.fetching = true
		return p, p.fetchPrefs()

	case prefsMsg:
		// On a failure before the first load, the next status poll retries.
		p.fetching = false
		p.err = msg.err
		if msg.err != nil {
			return p, nil
		}
		p.loaded = true
		p.prefs = msg.prefs
		for flag, v := range p.staged { // drop changes that are now in effect
			p.stage(flag, v)
		}
		return p, nil

	case actionMsg:
		return p.onAction(msg)

	case tea.KeyMsg:
		if p.editing {
			return p.onEditKey(msg)
		}
		return p.onKey(msg)
	}
	return p, nil
}

func exitOptions(s tailscale.Status) []option {
	opts := []option{{"(none)", ""}}
	var nodes []tailscale.Peer
	for _, peer := range s.Peer {
		if peer.ExitNodeOption {
			nodes = append(nodes, peer)
		}
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].HostName < nodes[j].HostName })
	for _, n := range nodes {
		opts = append(opts, option{n.HostName, firstIP(n.TailscaleIPs)})
	}
	return opts
}

func (p prefsTab) onKey(msg tea.KeyMsg) (tab, tea.Cmd) {
	rows := p.rows()
	switch {
	case key.Matches(msg, p.keys.Up):
		p.focus.move(-1)
	case key.Matches(msg, p.keys.Down):
		p.focus.move(1)
	case key.Matches(msg, p.keys.Edit):
		if !p.loaded || p.focus.active >= len(rows) {
			return p, nil
		}
		return p.activate(rows[p.focus.active])
	case key.Matches(msg, p.keys.Apply):
		return p.review()
	case key.Matches(msg, p.keys.Discard):
		if len(p.staged) == 0 {
			p.result = ""
			return p, nil
		}
		p.staged = map[string]string{}
		p.result = "Discarded unapplied changes."
	case key.Matches(msg, p.keys.Connect):
		return p, openModal(connectModal(p.client))
	case key.Matches(msg, p.keys.Disconnect):
		return p, openModal(disconnectModal(p.client))
	case key.Matches(msg, p.keys.Logout):
		return p, openModal(&modal{
			title:       "Log out of Tailscale?",
			lines:       []string{"This expires the node key. You will need to log in again to reconnect."},
			confirmWord: "logout",
			onYes:       func() tea.Cmd { return runAction("logout", p.client.Logout) },
		})
	}
	return p, nil
}

// activate changes the selected row: toggle, cycle, or open a text edit.
func (p prefsTab) activate(r prefRow) (tab, tea.Cmd) {
	switch r.kind {
	case rowBool:
		next := "true"
		if p.value(r.flag) == "true" {
			next = "false"
		}
		p.stage(r.flag, next)
	case rowEnum:
		cur := p.value(r.flag)
		next := r.opts[0].value
		for i, o := range r.opts {
			if o.value == cur {
				next = r.opts[(i+1)%len(r.opts)].value
				break
			}
		}
		p.stage(r.flag, next)
	case rowText:
		p.editing = true
		p.input.SetValue(p.value(r.flag))
		p.input.CursorEnd()
		p.input.Focus()
	}
	return p, nil
}

func (p prefsTab) onEditKey(msg tea.KeyMsg) (tab, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEnter:
		p.stage(p.rows()[p.focus.active].flag, strings.TrimSpace(p.input.Value()))
		p.editing = false
		p.input.Blur()
		return p, nil
	case tea.KeyEsc:
		p.editing = false
		p.input.Blur()
		return p, nil
	}
	var cmd tea.Cmd
	p.input, cmd = p.input.Update(msg)
	return p, cmd
}

// review opens a confirmation that lists every staged change.
func (p prefsTab) review() (tab, tea.Cmd) {
	changes := p.changes()
	if len(changes) == 0 {
		p.result = "Nothing to apply."
		return p, nil
	}
	var lines []string
	for _, r := range p.rows() {
		v, ok := p.staged[r.flag]
		if !ok {
			continue
		}
		old := prefValues(p.prefs)[r.flag]
		lines = append(lines, fmt.Sprintf("%s: %s → %s", r.label, displayValue(r, old), displayValue(r, v)))
	}
	return p, openModal(&modal{
		title: fmt.Sprintf("Apply %s?", plural(len(changes), "change")),
		lines: lines,
		onYes: func() tea.Cmd { return p.applyCmd(changes, "") },
	})
}

func (p prefsTab) applyCmd(changes []tailscale.Change, risk string) tea.Cmd {
	return applyChanges(p.client, changes, risk)
}

// applyChanges sends preference changes to the CLI. Any tab may use it: the
// result is an actionMsg, and the Preferences tab reports it and handles the
// risk prompt. The caller must have asked the user first.
func applyChanges(client *tailscale.Client, changes []tailscale.Change, risk string) tea.Cmd {
	return func() tea.Msg {
		err := client.Set(context.Background(), changes, risk)
		return actionMsg{op: "apply", err: err, changes: changes, risk: risk}
	}
}

// connectModal and disconnectModal are shared with the Dashboard. The result
// is an actionMsg, which the Preferences tab reports.
func connectModal(client *tailscale.Client) *modal {
	return &modal{
		title: "Connect this machine?",
		lines: []string{"It will be reachable from your tailnet."},
		onYes: func() tea.Cmd { return runAction("up", client.Up) },
	}
}

func disconnectModal(client *tailscale.Client) *modal {
	return &modal{
		title:  "Disconnect this machine?",
		lines:  []string{"Other devices will stop reaching it until you connect again."},
		danger: true,
		onYes:  func() tea.Cmd { return runAction("down", client.Down) },
	}
}

func runAction(op string, fn func(context.Context) error) tea.Cmd {
	return func() tea.Msg {
		return actionMsg{op: op, err: fn(context.Background())}
	}
}

func (p prefsTab) fetchPrefs() tea.Cmd {
	client := p.client
	return func() tea.Msg {
		pr, err := client.Prefs(context.Background())
		return prefsMsg{prefs: pr, err: err}
	}
}

func (p prefsTab) onAction(msg actionMsg) (tab, tea.Cmd) {
	if msg.op == "apply" && msg.err != nil {
		var te *tailscale.Error
		if errors.As(msg.err, &te) && te.Kind == tailscale.KindRiskPrompt && msg.risk == "" {
			// The CLI needs explicit consent: ask before retrying with it.
			changes := msg.changes
			return p, openModal(&modal{
				title:  "This change may disconnect your SSH session",
				lines:  []string{"Continue anyway? Your current SSH session may drop."},
				danger: true,
				onYes:  func() tea.Cmd { return p.applyCmd(changes, "lose-ssh") },
			})
		}
		p.result = "Apply failed: " + describe(msg.err)
		return p, notifyError(p.result)
	}
	if msg.err != nil {
		p.result = msg.op + " failed: " + describe(msg.err)
		return p, notifyError(p.result)
	}
	p.result = ""
	done := map[string]string{"up": "Connected.", "down": "Disconnected.", "logout": "Logged out."}[msg.op]
	if msg.op == "apply" {
		for _, c := range msg.changes { // other staged changes stay
			p.stage(c.Flag, prefValues(p.prefs)[c.Flag])
		}
		done = "Applied " + plural(len(msg.changes), "change") + "."
	}
	return p, tea.Batch(notify(done), refreshAll)
}

// describe gives a short message for an error, with a hint when there is one.
func describe(err error) string {
	var te *tailscale.Error
	if errors.As(err, &te) {
		if h := te.Hint(); h != "" {
			return te.Kind.String() + ". " + h
		}
		return te.Detail()
	}
	return err.Error()
}

// displayValue shows a stored value the way the user sees it.
func displayValue(r prefRow, v string) string {
	switch r.kind {
	case rowBool:
		if v == "true" {
			return "on"
		}
		return "off"
	case rowEnum:
		for _, o := range r.opts {
			if o.value == v {
				return o.label
			}
		}
		if v == "" {
			return "(none)"
		}
		return v
	default:
		if v == "" {
			return "(none)"
		}
		return v
	}
}

func (p prefsTab) view(snap snapshot) string {
	if !p.loaded {
		if snap.err != nil {
			return errorText(snap.err)
		}
		if p.err != nil {
			return errorText(p.err) + "\n\n" + styles.Subtitle.Render("Retrying…")
		}
		return styles.Subtitle.Render("Loading preferences…")
	}

	var b strings.Builder
	for i, r := range p.rows() {
		val := styles.Value.Render(displayValue(r, p.value(r.flag)))
		if p.editing && p.focus.is(i) {
			val = p.input.View()
		}
		b.WriteString(fieldRow(p.focus.is(i), r.label, 14, val))
		if _, changed := p.staged[r.flag]; changed {
			b.WriteString(styles.Warn.Render("  *"))
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(styles.Subtitle.Render(p.rows()[p.focus.active].desc))
	b.WriteString("\n\n")
	if p.err != nil {
		b.WriteString(errorText(p.err))
		b.WriteString("\n")
	}
	if n := len(p.staged); n > 0 {
		b.WriteString(styles.Warn.Render(plural(n, "unapplied change") + ": a reviews and applies, esc discards"))
		b.WriteString("\n")
	}
	if p.result != "" {
		b.WriteString(styles.Subtitle.Render(p.result))
	}
	return strings.TrimRight(b.String(), "\n")
}

func (p prefsTab) resize(width, _ int) tab {
	p.input.Width = max(width-18, 8) // 18: marker, label, and cursor
	return p
}
