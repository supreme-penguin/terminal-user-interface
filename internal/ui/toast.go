package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	maxToasts     = 3
	toastGood     = 5 * time.Second
	toastBad      = 12 * time.Second // errors take longer to read
	maxToastWidth = 48
)

// toast is a short message over the bottom-right corner. It never takes keys.
type toast struct {
	text  string
	bad   bool
	until time.Time
}

// toastMsg asks the root model to show a toast. Tabs send it with notify, so
// the outcome of background work is seen from any tab.
type toastMsg struct {
	text string
	bad  bool
}

func notify(text string) tea.Cmd {
	return func() tea.Msg { return toastMsg{text: text} }
}

func notifyError(text string) tea.Cmd {
	return func() tea.Msg { return toastMsg{text: text, bad: true} }
}

// addToast appends a toast. A repeat of a visible message restarts its time
// instead of stacking, and the oldest toast goes when there are too many.
func addToast(list []toast, msg toastMsg, now time.Time) []toast {
	life := toastGood
	if msg.bad {
		life = toastBad
	}
	var out []toast
	for _, t := range liveToasts(list, now) {
		if t.text != msg.text {
			out = append(out, t)
		}
	}
	out = append(out, toast{text: msg.text, bad: msg.bad, until: now.Add(life)})
	if len(out) > maxToasts {
		out = out[len(out)-maxToasts:]
	}
	return out
}

// liveToasts drops expired toasts. There is no timer per toast: the status
// poll redraws the screen every few seconds, which is precise enough.
func liveToasts(list []toast, now time.Time) []toast {
	var out []toast
	for _, t := range list {
		if t.until.After(now) {
			out = append(out, t)
		}
	}
	return out
}

func toastsView(list []toast, width int) string {
	var cards []string
	for _, t := range list {
		style, icon := styles.ToastGood, "✓ "
		if t.bad {
			style, icon = styles.ToastBad, "× "
		}
		text := icon + t.text
		inner := min(lipgloss.Width(text), maxToastWidth, max(width-8, 10))
		cards = append(cards, style.Width(inner+2).Render(text)) // 2: padding
	}
	return lipgloss.JoinVertical(lipgloss.Right, cards...)
}
