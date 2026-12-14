package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// listItem is one row of a listMenu.
type listItem struct {
	text string
	hint string // muted, at the right edge
	good bool   // drawn in the "good" color, for a row that accepts
}

// listMenu is a selectable list that scrolls to keep its cursor visible. The
// owner keeps the items and passes their number, since they change with filters.
type listMenu struct{ cursor int }

// move steps the cursor, stopping at the ends, and reports whether it moved.
func (l *listMenu) move(d, n int) bool {
	next := max(min(l.cursor+d, n-1), 0)
	moved := next != l.cursor
	l.cursor = next
	return moved
}

// view draws the visible rows in width cells. A list without focus keeps its
// cursor, but not in the bright color. A scrollbar shows when rows are hidden.
func (l listMenu) view(items []listItem, width, height int, focused bool) string {
	start, end := window(l.cursor, len(items), height)
	hidden := end-start < len(items)
	inner := width
	if hidden {
		inner-- // scrollbar column
	}
	var lines []string
	for i := start; i < end; i++ {
		it := items[i]
		marker, style := "  ", styles.Value
		if it.good {
			style = styles.Good
		}
		if i == l.cursor {
			marker = "› "
			if focused {
				style = styles.Selected
			}
		}
		room := inner
		if it.hint != "" {
			room -= lipgloss.Width(it.hint) + 1
		}
		text := ansi.Truncate(marker+it.text, max(room, 1), "…")
		gap := inner - lipgloss.Width(text) - lipgloss.Width(it.hint)
		lines = append(lines, style.Render(text)+strings.Repeat(" ", max(gap, 0))+styles.Subtitle.Render(it.hint))
	}
	if hidden && len(lines) > 0 {
		addScrollbar(lines, float64(start)/float64(len(items)-len(lines)), len(items))
	}
	return strings.Join(lines, "\n")
}

// addScrollbar appends a one-column bar to lines that show part of total
// rows. at is the position, from 0 (top) to 1 (bottom).
func addScrollbar(lines []string, at float64, total int) {
	h := len(lines)
	thumb := max(h*h/total, 1)
	start := int(at*float64(h-thumb) + 0.5)
	for i := range lines {
		mark := styles.Divider.Render("│")
		if i >= start && i < start+thumb {
			mark = styles.Status.Render("┃")
		}
		lines[i] += mark
	}
}
