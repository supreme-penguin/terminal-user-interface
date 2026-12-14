package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// modal is a confirmation dialog, drawn over the dimmed screen. While one is
// open it takes all keys.
//
// There are three strengths, matched to what a mistake would cost:
//   - plain: y or enter confirms.
//   - danger: only y confirms, and enter cancels, so a stray enter is safe.
//   - typed (confirmWord set): the user types the word, then presses enter.
type modal struct {
	title       string
	lines       []string
	onYes       func() tea.Cmd // run when the user confirms
	danger      bool
	confirmWord string

	input    textinput.Model // typed modals only
	mismatch bool            // the last enter did not match confirmWord
}

// openModalMsg asks the root model to show a modal. Tabs send this instead of
// holding a reference to the root model.
type openModalMsg struct{ m *modal }

func openModal(m *modal) tea.Cmd {
	if m.confirmWord != "" {
		m.input = newInput()
		m.input.CharLimit = 32
		m.input.Focus()
	}
	return func() tea.Msg { return openModalMsg{m: m} }
}

// handleKey returns the modal to keep showing (nil once answered) and the
// command to run.
func (m modal) handleKey(msg tea.KeyMsg, keys keyMap) (*modal, tea.Cmd) {
	if m.confirmWord != "" {
		switch msg.Type {
		case tea.KeyEsc:
			return nil, nil
		case tea.KeyEnter:
			if strings.TrimSpace(m.input.Value()) == m.confirmWord {
				return nil, m.onYes()
			}
			m.mismatch = true
			return &m, nil
		}
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		m.mismatch = false
		return &m, cmd
	}

	switch {
	case m.danger && msg.Type == tea.KeyEnter:
		return nil, nil
	case key.Matches(msg, keys.Yes):
		return nil, m.onYes()
	case key.Matches(msg, keys.No):
		return nil, nil
	}
	return &m, nil
}

// view renders the dialog box within the given outer size. When there are more
// lines than fit, the middle is cut so the title and the keys stay visible.
func (m *modal) view(maxW, maxH int) string {
	title, border := styles.Warn, styles.Dialog
	if m.danger || m.confirmWord != "" {
		title = styles.Bad
		border = border.BorderForeground(title.GetForeground())
	}

	hint := "y / enter: confirm   ·   n / esc: cancel"
	switch {
	case m.confirmWord != "":
		hint = "enter: confirm   ·   esc: cancel"
	case m.danger:
		hint = "y: confirm   ·   n / esc / enter: cancel"
	}

	var foot []string
	if m.confirmWord != "" {
		foot = append(foot, styles.Label.Render("Type "+m.confirmWord+" to confirm: ")+m.input.View())
		warning := ""
		if m.mismatch {
			warning = styles.Warn.Render("That does not match " + m.confirmWord + ".")
		}
		foot = append(foot, warning)
	}
	foot = append(foot, styles.Subtitle.Render(hint))

	// The frame takes 6 columns and 4 rows.
	inner := lipgloss.Width(m.title)
	for _, l := range append(append([]string{}, m.lines...), foot...) {
		inner = max(inner, lipgloss.Width(l))
	}
	inner = max(min(inner, maxW-6, 72), 10)
	wrap := func(s string) []string {
		return strings.Split(lipgloss.NewStyle().Width(inner).Render(s), "\n")
	}

	head := append(wrap(title.Render(m.title)), "")
	tail := []string{""}
	for _, l := range foot {
		tail = append(tail, wrap(l)...)
	}
	var body []string
	for _, l := range m.lines {
		body = append(body, wrap(styles.Value.Render(l))...)
	}
	if room := max(maxH-4-len(head)-len(tail), 1); len(body) > room {
		hidden := len(body) - room + 1
		body = append(body[:room-1], styles.Subtitle.Render(fmt.Sprintf("… %d more lines", hidden)))
	}
	return border.Render(strings.Join(append(append(head, body...), tail...), "\n"))
}
