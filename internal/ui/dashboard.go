package ui

import (
	"errors"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"terminal-user-interface/internal/tailscale"
)

// dashboard shows the local node's connection state and tailnet summary.
// It has no state of its own: it renders the shared snapshot.
type dashboard struct{}

func newDashboard() dashboard { return dashboard{} }

func (d dashboard) title() string { return "Dashboard" }

func (d dashboard) update(msg tea.Msg) (tab, tea.Cmd) { return d, nil }

func (d dashboard) help() []key.Binding { return nil }

func (d dashboard) view(snap snapshot) string {
	if !snap.loaded {
		return styles.Subtitle.Render("Connecting to tailscaled…")
	}

	var b strings.Builder
	if snap.err != nil {
		b.WriteString(errorText(snap.err))
		if snap.updated.IsZero() {
			return b.String()
		}
		b.WriteString("\n")
		b.WriteString(styles.Subtitle.Render("Showing last known state from " + snap.updated.Format("15:04:05")))
		b.WriteString("\n\n")
	}

	s := snap.status
	online := 0
	for _, p := range s.Machines() {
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
		{"Peers online", fmt.Sprintf("%d of %d", online, len(s.Machines()))},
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
		out := styles.Bad.Render("Error: " + te.Detail())
		if hint := te.Hint(); hint != "" {
			out += "\n" + styles.Subtitle.Render(hint)
		}
		return out
	}
	return styles.Bad.Render("Error: " + err.Error())
}

// capturing is false: this tab takes no typed text.
func (d dashboard) capturing() bool { return false }

// resize does nothing: the content is short and the root model cuts it.
func (d dashboard) resize(_, _ int) tab { return d }
