package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// scrollArea shows text that may be taller than its pane, with a scrollbar
// in the last column when it is. Long lines wrap.
type scrollArea struct {
	vp   viewport.Model
	text string
}

// setSize changes the pane size, keeping the scroll position where possible.
func (s *scrollArea) setSize(width, height int) {
	width, height = max(width, 1), max(height, 1)
	if width == s.vp.Width && height == s.vp.Height {
		return
	}
	s.vp.Width, s.vp.Height = width, height
	s.layout()
}

// setText replaces the text, keeping the scroll position where possible.
func (s *scrollArea) setText(text string) {
	if text == s.text {
		return
	}
	s.text = text
	s.layout()
}

func (s *scrollArea) top() { s.vp.GotoTop() }

func (s *scrollArea) layout() {
	if s.vp.Width == 0 {
		return // not sized yet
	}
	offset := s.vp.YOffset
	text := expandTabs(s.text)
	// The last column is kept free for the scrollbar.
	s.vp.SetContent(lipgloss.NewStyle().Width(max(s.vp.Width-1, 1)).Render(text))
	s.vp.SetYOffset(offset) // clamps to the new content
}

func (s scrollArea) overflows() bool { return s.vp.TotalLineCount() > s.vp.Height }

// update scrolls on the paging keys and the mouse wheel.
func (s *scrollArea) update(msg tea.Msg, keys keyMap) {
	switch msg := msg.(type) {
	case tea.MouseMsg:
		if d := wheel(msg); d < 0 {
			s.vp.ScrollUp(3)
		} else if d > 0 {
			s.vp.ScrollDown(3)
		}
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.PageUp):
			s.vp.PageUp()
		case key.Matches(msg, keys.PageDown):
			s.vp.PageDown()
		case key.Matches(msg, keys.Top):
			s.vp.GotoTop()
		case key.Matches(msg, keys.Bottom):
			s.vp.GotoBottom()
		}
	}
}

func (s scrollArea) view() string {
	if !s.overflows() {
		return s.vp.View()
	}
	h, total := s.vp.Height, s.vp.TotalLineCount()
	thumb := max(h*h/total, 1)
	start := int(s.vp.ScrollPercent()*float64(h-thumb) + 0.5)

	lines := strings.Split(s.vp.View(), "\n")
	for i := range lines {
		mark := styles.Divider.Render("│")
		if i >= start && i < start+thumb {
			mark = styles.Status.Render("┃")
		}
		lines[i] = fit(lines[i], max(s.vp.Width-1, 1), 1) + mark
	}
	return strings.Join(lines, "\n")
}

// wheel reads a mouse event: -1 for wheel up, 1 for wheel down, else 0.
func wheel(msg tea.MouseMsg) int {
	switch msg.Button {
	case tea.MouseButtonWheelUp:
		return -1
	case tea.MouseButtonWheelDown:
		return 1
	}
	return 0
}

// expandTabs replaces tabs with spaces up to the next 8-column stop, so CLI
// tables keep their alignment.
func expandTabs(s string) string {
	s = strings.ReplaceAll(s, "\r", "")
	if !strings.Contains(s, "\t") {
		return s
	}
	var b strings.Builder
	col := 0
	for _, r := range s {
		switch r {
		case '\t':
			n := 8 - col%8
			b.WriteString(strings.Repeat(" ", n))
			col += n
		case '\n':
			b.WriteRune(r)
			col = 0
		default:
			b.WriteRune(r)
			col++
		}
	}
	return b.String()
}
