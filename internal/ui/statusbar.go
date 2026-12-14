package ui

import (
	"errors"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"terminal-user-interface/internal/tailscale"
)

// statusBarView is the one-row strip above the key hints: connection state on
// the left, and unapplied changes and the time of the last update on the right.
func (m Model) statusBarView() string {
	var left, right []string
	s := m.snap.status

	switch {
	case !m.snap.loaded:
		left = append(left, styles.Warn.Render("◌ connecting…"))
	case m.snap.err != nil:
		kind := "error"
		var te *tailscale.Error
		if errors.As(m.snap.err, &te) {
			kind = te.Kind.String()
		}
		left = append(left, styles.Bad.Render("✕ "+kind), styles.Subtitle.Render("retrying"))
	case s.BackendState == "Running":
		left = append(left, styles.Good.Render("● connected"))
	default:
		left = append(left, styles.Warn.Render("○ "+strings.ToLower(s.BackendState)))
	}
	if m.snap.loaded && m.snap.err == nil {
		if s.Self != nil {
			left = append(left, styles.Value.Render(s.Self.HostName))
		}
		for _, p := range s.Machines() {
			if p.ExitNode {
				left = append(left, styles.Value.Render("exit via "+p.HostName))
			}
		}
	}

	if n := m.pending(); n > 0 {
		right = append(right, styles.Warn.Render(plural(n, "unapplied change")))
	}
	if !m.snap.updated.IsZero() {
		right = append(right, styles.Subtitle.Render("updated "+m.snap.updated.Format("15:04:05")))
	}

	sep := styles.Subtitle.Render(" · ")
	l, r := " "+strings.Join(left, sep), strings.Join(right, sep)+" "
	gap := m.width - lipgloss.Width(l) - lipgloss.Width(r)
	if gap < 2 { // too narrow for both: the connection state matters more
		return fitWidth(l, m.width)
	}
	return l + strings.Repeat(" ", gap) + r
}
