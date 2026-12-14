package ui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"terminal-user-interface/internal/tailscale"
)

// pollInterval is how often the dashboard refreshes its status.
const pollInterval = 3 * time.Second

type pollMsg time.Time

type statusMsg struct {
	status tailscale.Status
	err    error
}

// dashboard shows the local node's connection state and tailnet summary.
type dashboard struct {
	client  *tailscale.Client
	loaded  bool // true after the first fetch completes (success or failure)
	status  tailscale.Status
	err     error
	updated time.Time
}

func newDashboard(client *tailscale.Client) dashboard {
	return dashboard{client: client}
}

func (d dashboard) title() string { return "Dashboard" }

func (d dashboard) init() tea.Cmd {
	return tea.Batch(d.fetch(), pollAfter())
}

func (d dashboard) refresh() tea.Cmd { return d.fetch() }

func (d dashboard) update(msg tea.Msg) (tab, tea.Cmd) {
	switch msg := msg.(type) {
	case pollMsg:
		return d, tea.Batch(d.fetch(), pollAfter())
	case statusMsg:
		d.loaded = true
		d.err = msg.err
		if msg.err == nil {
			d.status = msg.status
			d.updated = time.Now()
		}
	}
	return d, nil
}

// fetch runs status in the background; the result arrives as a statusMsg.
func (d dashboard) fetch() tea.Cmd {
	client := d.client
	return func() tea.Msg {
		s, err := client.Status(context.Background())
		return statusMsg{status: s, err: err}
	}
}

func pollAfter() tea.Cmd {
	return tea.Tick(pollInterval, func(t time.Time) tea.Msg { return pollMsg(t) })
}

func (d dashboard) view(width int) string {
	var b strings.Builder

	if !d.loaded {
		return styles.Subtitle.Render("Connecting to tailscaled…")
	}

	if d.err != nil {
		b.WriteString(errorText(d.err))
		if !d.updated.IsZero() {
			b.WriteString("\n\n")
			b.WriteString(styles.Subtitle.Render("Showing last known state from " + d.updated.Format("15:04:05")))
			b.WriteString("\n")
		} else {
			return b.String()
		}
		b.WriteString("\n")
	}

	s := d.status
	online := 0
	for _, p := range s.Peer {
		if p.Online {
			online++
		}
	}
	self := "(unknown)"
	if s.Self != nil {
		self = strings.TrimSuffix(s.Self.DNSName, ".")
	}

	rows := [][2]string{
		{"State", stateText(s.BackendState)},
		{"This machine", self},
		{"Tailscale IPs", strings.Join(s.TailscaleIPs, ", ")},
		{"Tailnet", s.MagicDNSSuffix},
		{"Peers online", fmt.Sprintf("%d of %d", online, len(s.Peer))},
		{"Version", s.Version},
	}
	for _, r := range rows {
		b.WriteString(styles.Label.Render(fmt.Sprintf("%-14s", r[0])))
		b.WriteString(styles.Value.Render(r[1]))
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// stateText styles the backend state by how healthy it is.
func stateText(state string) string {
	switch state {
	case "Running":
		return styles.Good.Render("Running")
	case "":
		return styles.Warn.Render("unknown")
	default:
		return styles.Warn.Render(state)
	}
}

// errorText renders a CLI failure with its hint, if it has one.
func errorText(err error) string {
	var te *tailscale.Error
	if errors.As(err, &te) {
		out := styles.Bad.Render("Error: " + te.Kind.String())
		if hint := te.Hint(); hint != "" {
			out += "\n" + styles.Subtitle.Render(hint)
		}
		return out
	}
	return styles.Bad.Render("Error: " + err.Error())
}
