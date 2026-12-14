package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// modal is a confirmation dialog. While one is open it takes all keys.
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

func (m *modal) view() string {
	title := styles.Warn
	if m.danger || m.confirmWord != "" {
		title = styles.Bad
	}

	var b strings.Builder
	b.WriteString(title.Render(m.title))
	b.WriteString("\n\n")
	for _, l := range m.lines {
		b.WriteString(styles.Value.Render(l))
		b.WriteString("\n")
	}
	b.WriteString("\n")
	switch {
	case m.confirmWord != "":
		b.WriteString(styles.Label.Render("Type " + m.confirmWord + " to confirm: "))
		b.WriteString(m.input.View())
		b.WriteString("\n")
		if m.mismatch {
			b.WriteString(styles.Warn.Render("That does not match " + m.confirmWord + "."))
		}
		b.WriteString("\n")
		b.WriteString(styles.Subtitle.Render("enter: confirm   ·   esc: cancel"))
	case m.danger:
		b.WriteString(styles.Subtitle.Render("y: confirm   ·   n / esc / enter: cancel"))
	default:
		b.WriteString(styles.Subtitle.Render("y / enter: confirm   ·   n / esc: cancel"))
	}
	return b.String()
}
