package ui

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"

	"terminal-user-interface/internal/tailscale"
)

// pingMsg carries the result of pinging one peer.
type pingMsg struct {
	peerID string
	result tailscale.PingResult
	err    error
}

// peersTab lists the other machines on the tailnet with a detail pane for
// the selected one.
type peersTab struct {
	client  *tailscale.Client
	keys    keyMap
	table   table.Model
	peers   []tailscale.Peer // same order as the table rows; self excluded
	pings   map[string]string
	pinging string // peer ID currently being pinged, or ""
}

func newPeers(client *tailscale.Client, keys keyMap) peersTab {
	cols := []table.Column{
		{Title: "Name", Width: 22},
		{Title: "Address", Width: 16},
		{Title: "OS", Width: 9},
		{Title: "State", Width: 8},
		{Title: "Path", Width: 12},
	}
	return peersTab{
		client: client,
		keys:   keys,
		table:  newTable(cols, 10),
		pings:  map[string]string{},
	}
}

func (p peersTab) title() string { return "Peers" }

func (p peersTab) help() []key.Binding {
	return []key.Binding{p.keys.Ping}
}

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
			p.pings[msg.peerID] = "ping failed: " + msg.err.Error()
		} else {
			p.pings[msg.peerID] = msg.result.Summary()
		}
		return p, nil

	case tea.KeyMsg:
		if key.Matches(msg, p.keys.Ping) {
			return p.startPing()
		}
	}

	var cmd tea.Cmd
	p.table, cmd = p.table.Update(msg)
	return p, cmd
}

// setPeers rebuilds the table from a fresh status, sorted by host name.
func (p *peersTab) setPeers(s tailscale.Status) {
	peers := make([]tailscale.Peer, 0, len(s.Peer))
	for _, peer := range s.Peer {
		peers = append(peers, peer)
	}
	sort.Slice(peers, func(i, j int) bool { return peers[i].HostName < peers[j].HostName })
	p.peers = peers

	rows := make([]table.Row, 0, len(peers))
	for _, peer := range peers {
		state := styles.Good.Render("online")
		if !peer.Online {
			state = styles.Subtitle.Render("offline")
		}
		rows = append(rows, table.Row{
			peer.HostName,
			firstIP(peer.TailscaleIPs),
			peer.OS,
			state,
			pathText(peer),
		})
	}
	p.table.SetRows(rows)
}

func (p peersTab) selected() (tailscale.Peer, bool) {
	i := p.table.Cursor()
	if i < 0 || i >= len(p.peers) {
		return tailscale.Peer{}, false
	}
	return p.peers[i], true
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

func (p peersTab) view(width int, snap snapshot) string {
	if !snap.loaded {
		return styles.Subtitle.Render("Loading peers…")
	}
	if snap.err != nil && len(p.peers) == 0 {
		return errorText(snap.err)
	}
	if len(p.peers) == 0 {
		return styles.Subtitle.Render("No other machines on this tailnet yet.")
	}

	var b strings.Builder
	b.WriteString(p.table.View())
	b.WriteString("\n\n")

	peer, ok := p.selected()
	if !ok {
		return b.String()
	}
	b.WriteString(detailText(peer))
	if res, ok := p.pings[peer.ID]; ok {
		b.WriteString(styles.Label.Render(fmt.Sprintf("%-14s", "Last ping")))
		b.WriteString(styles.Value.Render(res))
		b.WriteString("\n")
	}
	if p.pinging == peer.ID {
		b.WriteString(styles.Subtitle.Render("pinging…"))
	}
	return strings.TrimRight(b.String(), "\n")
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
		b.WriteString(styles.Label.Render(fmt.Sprintf("%-14s", r[0])))
		b.WriteString(styles.Value.Render(r[1]))
		b.WriteString("\n")
	}
	return b.String()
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

// capturing is false: this tab takes no typed text.
func (p peersTab) capturing() bool { return false }
