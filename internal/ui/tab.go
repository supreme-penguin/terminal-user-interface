package ui

import (
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"

	"terminal-user-interface/internal/tailscale"
)

// snapshot is the shared, read-only view of the latest status poll. The root
// model owns it; tabs receive it in view and derive their own state from the
// statusMsg they see in update.
type snapshot struct {
	status  tailscale.Status
	err     error
	loaded  bool      // true once the first poll has finished
	updated time.Time // when status last succeeded
}

// tab is one top-level screen. The root Model routes messages to tabs.
type tab interface {
	// title is the label shown in the tab bar.
	title() string
	// update handles a message. Non-key messages reach every tab, so each tab
	// must ignore messages it does not own. Key messages reach only the
	// active tab, and only when the key is not a global binding.
	update(msg tea.Msg) (tab, tea.Cmd)
	// resize tells the tab how many cells its body has. The root model calls
	// it whenever that changes, so update can scroll by the same sizes that
	// view draws with.
	resize(width, height int) tab
	// view renders the tab body. Anything past the body size is cut.
	view(snap snapshot) string
	// help lists the tab-specific bindings shown in the footer.
	help() []key.Binding
	// capturing reports whether the tab is taking typed text (for example an
	// open text field). While it is, global keys such as q and ? are not
	// handled by the root model, so they can be typed.
	capturing() bool
}

// refreshMsg asks every tab to re-read the data it fetched itself. The root
// model sends it when the user refreshes and when the daemon comes back after
// failing, so a tab that loaded during an outage does not stay broken.
type refreshMsg struct{}

func refreshAll() tea.Msg { return refreshMsg{} }

// pender is implemented by tabs that can hold changes the user has not
// applied yet. The root model warns before quitting while any are pending.
type pender interface {
	pending() int
}

// typingHelper is implemented by tabs that list their own footer keys while
// capturing, when the keys differ from those of a plain text field.
type typingHelper interface {
	typingHelp() []key.Binding // nil for a plain text field
}

// newTable builds a bubbles table with the app's palette. Cells must be plain
// text: the table cuts them without understanding ANSI codes, so a styled
// cell loses its text on a color terminal.
func newTable(columns []table.Column, height int) table.Model {
	t := table.New(
		table.WithColumns(columns),
		table.WithFocused(true),
		table.WithHeight(height),
	)
	s := table.DefaultStyles()
	s.Header = s.Header.Bold(true).Foreground(styles.Title.GetBackground())
	s.Selected = styles.Selected
	t.SetStyles(s)
	return t
}
