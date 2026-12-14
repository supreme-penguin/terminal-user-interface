package ui

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"terminal-user-interface/internal/tailscale"
)

// remoteDoneMsg reports that an interactive ssh or nc session has ended.
type remoteDoneMsg struct {
	op  string
	err error
}

// pingMsg carries the result of pinging one peer.
type pingMsg struct {
	peerID string
	result tailscale.PingResult
	err    error
}

// pingRecord is the last ping outcome for a peer. The time is shown so an old
// result is not mistaken for the current state.
type pingRecord struct {
	text string
	at   time.Time
}

// peersTab lists the other machines on the tailnet with a detail pane for
// the selected one.
type peersTab struct {
	client  *tailscale.Client
	keys    keyMap
	table   table.Model
	all     []tailscale.Peer // every machine but this one, sorted by name
	peers   []tailscale.Peer // those matching the filter, in table row order
	pings   map[string]pingRecord
	pinging string // peer ID currently being pinged, or ""

	width, height int
	filter        textinput.Model
	filtering     bool

	port      textinput.Model // port prompt for `c`
	prompting bool
	remote    string // outcome of the last ssh or nc session
}

var peerColumns = []table.Column{
	{Title: "Name", Width: 22},
	{Title: "Address", Width: 16},
	{Title: "OS", Width: 9},
	{Title: "State", Width: 9},
	{Title: "Path", Width: 12},
}

func newPeers(client *tailscale.Client, keys keyMap) peersTab {
	filter := newInput()
	filter.Placeholder = "press / to filter by name, address, or OS"
	filter.CharLimit = 40
	port := newInput()
	port.Placeholder = "port"
	port.CharLimit = 5
	port.Width = 8
	return peersTab{
		client: client,
		keys:   keys,
		table:  newTable(peerColumns, 10),
		pings:  map[string]pingRecord{},
		filter: filter,
		port:   port,
	}
}

func (p peersTab) title() string { return "Peers" }

func (p peersTab) help() []key.Binding {
	return []key.Binding{p.keys.Ping, p.keys.SSH, p.keys.NC, p.keys.Filter, p.keys.Move}
}

func (p peersTab) capturing() bool { return p.prompting || p.filtering }

func (p peersTab) update(msg tea.Msg) (tab, tea.Cmd) {
	switch msg := msg.(type) {
	case statusMsg:
		if msg.err == nil {
			p.setPeers(msg.status)
		}
		return p, nil

	case pingMsg:
		p.pinging = ""
		if msg.err != nil {
			p.pings[msg.peerID] = pingRecord{"failed: " + describe(msg.err), time.Now()}
		} else {
			p.pings[msg.peerID] = pingRecord{msg.result.Summary(), time.Now()}
		}
		return p, nil

	case remoteDoneMsg:
		switch {
		case msg.err != nil:
			p.remote = msg.op + " ended with an error: " + msg.err.Error()
			return p, notifyError(p.remote)
		default:
			p.remote = ""
			return p, notify(msg.op + " session ended.")
		}

	case tea.MouseMsg:
		scrollTable(&p.table, msg)
		return p, nil

	case tea.KeyMsg:
		if p.prompting {
			return p.onPortKey(msg)
		}
		if p.filtering {
			return p.onFilterKey(msg)
		}
		switch {
		case key.Matches(msg, p.keys.Filter):
			p.filtering = true
			p.filter.Focus()
			return p, nil
		case msg.Type == tea.KeyEsc && p.filter.Value() != "":
			p.filter.SetValue("")
			p.showPeers()
			return p, nil
		case key.Matches(msg, p.keys.Ping):
			return p.startPing()
		case key.Matches(msg, p.keys.SSH):
			return p.startSSH()
		case key.Matches(msg, p.keys.NC):
			return p.openPortPrompt()
		}
	}

	if _, ok := msg.(tea.KeyMsg); !ok {
		return p, nil
	}
	before := p.table.Cursor()
	var cmd tea.Cmd
	p.table, cmd = p.table.Update(msg)
	if p.table.Cursor() != before {
		p.remote = "" // it was about the previously selected peer
	}
	return p, cmd
}

// setPeers rebuilds the table from a fresh status, sorted by host name.
func (p *peersTab) setPeers(s tailscale.Status) {
	peers := make([]tailscale.Peer, 0, len(s.Peer))
	for _, peer := range s.Machines() {
		peers = append(peers, peer)
	}
	sort.Slice(peers, func(i, j int) bool {
		if peers[i].HostName != peers[j].HostName {
			return peers[i].HostName < peers[j].HostName
		}
		return peers[i].ID < peers[j].ID // equal names must not swap between polls
	})
	p.all = peers
	p.showPeers()
}

// showPeers fills the table with the peers that match the filter. The same
// machine stays selected, so a poll never moves the target of an action.
func (p *peersTab) showPeers() {
	current, had := p.selected()
	q := strings.ToLower(strings.TrimSpace(p.filter.Value()))
	var peers []tailscale.Peer
	for _, peer := range p.all {
		text := strings.Join(append([]string{peer.HostName, peer.DNSName, peer.OS}, peer.TailscaleIPs...), " ")
		if strings.Contains(strings.ToLower(text), q) {
			peers = append(peers, peer)
		}
	}
	p.peers = peers

	rows := make([]table.Row, 0, len(peers))
	for _, peer := range peers {
		rows = append(rows, table.Row{
			peer.HostName,
			firstIP(peer.TailscaleIPs),
			peer.OS,
			onlineText(peer),
			pathText(peer),
		})
	}
	setTableRows(&p.table, rows)
	for i, peer := range peers {
		if had && peer.ID == current.ID {
			p.table.SetCursor(i)
		}
	}
}

// onFilterKey edits the filter. enter and esc both stop typing and keep the
// text; a second esc clears it.
func (p peersTab) onFilterKey(msg tea.KeyMsg) (tab, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEnter, tea.KeyEsc:
		p.filtering = false
		p.filter.Blur()
		return p, nil
	}
	var cmd tea.Cmd
	p.filter, cmd = p.filter.Update(msg)
	p.showPeers()
	return p, cmd
}

func (p peersTab) selected() (tailscale.Peer, bool) {
	i := p.table.Cursor()
	if i < 0 || i >= len(p.peers) {
		return tailscale.Peer{}, false
	}
	return p.peers[i], true
}

// peerTarget is the name to connect to: the MagicDNS name, else an address.
func peerTarget(peer tailscale.Peer) string {
	if name := strings.TrimSuffix(peer.DNSName, "."); name != "" {
		return name
	}
	return firstIP(peer.TailscaleIPs)
}

// startSSH hands the terminal to `tailscale ssh` until the session ends.
func (p peersTab) startSSH() (tab, tea.Cmd) {
	peer, ok := p.selected()
	if !ok {
		return p, nil
	}
	cmd, err := tailscale.SSHCommand(peerTarget(peer))
	if err != nil {
		p.remote = err.Error()
		return p, nil
	}
	return p, tea.ExecProcess(cmd, func(err error) tea.Msg {
		return remoteDoneMsg{op: "ssh", err: err}
	})
}

func (p peersTab) openPortPrompt() (tab, tea.Cmd) {
	if _, ok := p.selected(); !ok {
		return p, nil
	}
	p.prompting = true
	p.port.SetValue("")
	p.port.Focus()
	return p, nil
}

// onPortKey handles the port prompt: enter connects, esc cancels.
func (p peersTab) onPortKey(msg tea.KeyMsg) (tab, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEsc:
		p.prompting = false
		p.port.Blur()
		return p, nil
	case tea.KeyEnter:
		peer, ok := p.selected()
		p.prompting = false
		p.port.Blur()
		if !ok {
			return p, nil
		}
		cmd, err := tailscale.NCCommand(peerTarget(peer), p.port.Value())
		if err != nil {
			p.remote = err.Error()
			return p, nil
		}
		return p, tea.ExecProcess(cmd, func(err error) tea.Msg {
			return remoteDoneMsg{op: "nc", err: err}
		})
	}
	var cmd tea.Cmd
	p.port, cmd = p.port.Update(msg)
	return p, cmd
}

func (p peersTab) startPing() (tab, tea.Cmd) {
	peer, ok := p.selected()
	if !ok || p.pinging != "" {
		return p, nil
	}
	p.pinging = peer.ID
	client := p.client
	target := firstIP(peer.TailscaleIPs)
	if target == "" {
		target = strings.TrimSuffix(peer.DNSName, ".")
	}
	id := peer.ID
	return p, func() tea.Msg {
		res, err := client.Ping(context.Background(), target)
		return pingMsg{peerID: id, result: res, err: err}
	}
}

func (p peersTab) view(snap snapshot) string {
	if !snap.loaded {
		return styles.Subtitle.Render("Loading peers…")
	}
	if snap.err != nil && len(p.all) == 0 {
		return errorText(snap.err)
	}
	if len(p.all) == 0 {
		return styles.Subtitle.Render("No other machines on this tailnet yet.")
	}

	head := styles.Label.Render("Filter  ") + p.filter.View()
	if p.filter.Value() != "" {
		head += styles.Subtitle.Render(fmt.Sprintf("  %d of %d", len(p.peers), len(p.all)))
	}
	panes := p.panes()
	return fit(head, p.width, peerHeadRows) + "\n" + panes.render(p.table.View(), p.detailView())
}

// detailView is the second pane. Whatever the user just asked for comes
// first, so a short window does not hide it.
func (p peersTab) detailView() string {
	peer, ok := p.selected()
	if !ok {
		return styles.Subtitle.Render("No machine matches the filter. esc clears it.")
	}
	label := func(s string) string { return styles.Label.Render(fmt.Sprintf("%-12s", s)) }

	lines := []string{styles.Selected.Render(peer.HostName)}
	if p.prompting {
		lines = append(lines, label("Port")+p.port.View()+styles.Subtitle.Render("enter connects"))
	}
	if p.pinging == peer.ID {
		lines = append(lines, label("Ping")+styles.Subtitle.Render("waiting for replies…"))
	} else if res, ok := p.pings[peer.ID]; ok {
		lines = append(lines, label("Ping")+styles.Value.Render(res.text)+styles.Subtitle.Render(" ("+ago(res.at)+")"))
	}
	if p.remote != "" {
		lines = append(lines, styles.Warn.Render(p.remote))
	}
	return strings.Join(lines, "\n") + "\n" + detailText(peer)
}

// detailText shows the selected peer's fields as label/value rows.
func detailText(peer tailscale.Peer) string {
	rows := [][2]string{
		{"DNS name", strings.TrimSuffix(peer.DNSName, ".")},
		{"Addresses", strings.Join(peer.TailscaleIPs, ", ")},
		{"Path", pathText(peer)},
		{"Traffic", fmt.Sprintf("↓ %s  ↑ %s", humanBytes(peer.RxBytes), humanBytes(peer.TxBytes))},
		{"Last seen", ago(peer.LastSeen)},
		{"Key expiry", dateOrDash(peer.KeyExpiry)},
	}
	var b strings.Builder
	for _, r := range rows {
		b.WriteString(styles.Label.Render(fmt.Sprintf("%-12s", r[0])))
		b.WriteString(styles.Value.Render(r[1]))
		b.WriteString("\n")
	}
	return b.String()
}

// onlineText is the State cell. The symbol carries the state without color.
func onlineText(peer tailscale.Peer) string {
	if peer.Online {
		return "● online"
	}
	return "○ offline"
}

// pathText says how traffic reaches the peer: a direct address, or a relay region.
func pathText(peer tailscale.Peer) string {
	switch {
	case peer.CurAddr != "":
		return "direct"
	case peer.Relay != "":
		return "relay " + peer.Relay
	default:
		return "-"
	}
}

func firstIP(ips []string) string {
	if len(ips) == 0 {
		return ""
	}
	return ips[0]
}

// humanBytes formats a byte count with a binary unit.
func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}

// ago formats a past time as a short relative age, or "-" if unset.
func ago(t time.Time) string {
	if t.IsZero() || t.Year() < 2000 {
		return "-"
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%d min ago", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%d h ago", int(d.Hours()))
	default:
		return fmt.Sprintf("%d days ago", int(d.Hours()/24))
	}
}

func dateOrDash(t time.Time) string {
	if t.IsZero() || t.Year() < 2000 {
		return "-"
	}
	return t.Format("2006-01-02")
}

// peerHeadRows is the space above the panes: the filter row and a blank row.
const peerHeadRows = 2

func (p peersTab) panes() split {
	height := p.height - peerHeadRows
	s := newSplit(p.width, height, p.width*3/5, 34)
	if s.stacked {
		// The details need up to 8 rows; a long peer list gets the rest.
		s.rightH = min(8, height/2)
		s.leftH = height - s.rightH - 1
	}
	return s
}

func (p peersTab) resize(width, height int) tab {
	p.width, p.height = width, height
	s := p.panes()
	resizeTable(&p.table, peerColumns, s.leftW, s.leftH, 40)
	return p
}
