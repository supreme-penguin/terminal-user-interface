package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// modal is a confirmation dialog. While one is open it takes all keys, and
// it is replaced by the body of the screen until answered.
type modal struct {
	title string
	lines []string
	onYes func() tea.Cmd // run when the user confirms
}

// openModalMsg asks the root model to show a modal. Tabs send this instead of
// holding a reference to the root model.
type openModalMsg struct{ m *modal }

func (m *modal) view() string {
	var b strings.Builder
	b.WriteString(styles.Warn.Render(m.title))
	b.WriteString("\n\n")
	for _, l := range m.lines {
		b.WriteString(styles.Value.Render(l))
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(styles.Subtitle.Render("y / enter: confirm   ·   n / esc: cancel"))
	return b.String()
}
