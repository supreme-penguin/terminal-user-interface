package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// fit returns s as a block of exactly width by height cells: long lines wrap,
// short ones are padded, and lines past the bottom are cut.
func fit(s string, width, height int) string {
	if width < 1 || height < 1 {
		return ""
	}
	return lipgloss.NewStyle().
		Width(width).Height(height).
		MaxWidth(width).MaxHeight(height).
		Render(s)
}

// overlay draws top over base with its upper-left corner at column x, row y.
// The parts of base around it keep their text and styling.
func overlay(base, top string, x, y int) string {
	x, y = max(x, 0), max(y, 0)
	lines := strings.Split(base, "\n")
	for i, t := range strings.Split(top, "\n") {
		row := y + i
		if row >= len(lines) {
			break
		}
		left := ansi.Truncate(lines[row], x, "")
		if pad := x - ansi.StringWidth(left); pad > 0 {
			left += strings.Repeat(" ", pad)
		}
		right := ansi.TruncateLeft(lines[row], x+ansi.StringWidth(t), "")
		lines[row] = left + t + right
	}
	return strings.Join(lines, "\n")
}

// dim removes all styling and redraws the text muted, for the screen behind a dialog.
func dim(s string) string {
	lines := strings.Split(ansi.Strip(s), "\n")
	for i, l := range lines {
		lines[i] = styles.Subtitle.Render(l)
	}
	return strings.Join(lines, "\n")
}

// split divides a body into two panes: side by side when there is room,
// otherwise stacked.
type split struct {
	leftW, leftH, rightW, rightH int
	stacked                      bool
}

// newSplit sizes the panes. leftW is the wanted width of the first pane and
// minRight the narrowest useful second pane; below that the panes stack.
func newSplit(width, height, leftW, minRight int) split {
	if rightW := width - leftW - 3; rightW >= minRight { // 3: " │ "
		return split{leftW: leftW, leftH: height, rightW: rightW, rightH: height}
	}
	top := max(height/2, 3)
	return split{leftW: width, leftH: top, rightW: width, rightH: max(height-top-1, 1), stacked: true}
}

func (s split) render(left, right string) string {
	l, r := fit(left, s.leftW, s.leftH), fit(right, s.rightW, s.rightH)
	if s.stacked {
		return l + "\n" + styles.Divider.Render(strings.Repeat("─", s.leftW)) + "\n" + r
	}
	bar := strings.TrimSuffix(strings.Repeat(styles.Divider.Render(" │ ")+"\n", s.leftH), "\n")
	return lipgloss.JoinHorizontal(lipgloss.Top, l, bar, r)
}

// window returns the range of n items to show in height rows so that the
// cursor is visible.
func window(cursor, n, height int) (start, end int) {
	if height < 1 {
		return 0, 0
	}
	if n <= height {
		return 0, n
	}
	start = min(max(cursor-height/2, 0), n-height)
	return start, start + height
}

// fitColumns adapts table columns to width. The first column takes the spare
// space, up to maxFirst, or shrinks to 12; after that, columns are dropped
// from the right. Each column also has two cells of padding.
func fitColumns(base []table.Column, width, maxFirst int) []table.Column {
	cols := append([]table.Column(nil), base...)
	total := 0
	for _, c := range cols {
		total += c.Width + 2
	}
	cols[0].Width += width - total
	for i := len(cols) - 1; i > 0 && cols[0].Width < 12; i-- {
		cols[0].Width += cols[i].Width + 2
		cols[i].Width = 0 // the table skips zero-width columns
	}
	cols[0].Width = max(min(cols[0].Width, maxFirst), 1)
	return cols
}

// resizeTable fits a table to a pane. height includes the header row.
func resizeTable(t *table.Model, base []table.Column, width, height, maxFirst int) {
	t.SetColumns(fitColumns(base, width, maxFirst))
	t.SetWidth(width)
	t.SetHeight(max(height, 2))
	setTableRows(t, t.Rows())
}

// setTableRows replaces the rows and keeps a row selected. The table itself
// drops its cursor to -1 when it is empty and would leave it there.
func setTableRows(t *table.Model, rows []table.Row) {
	t.SetRows(rows)
	if len(rows) > 0 {
		t.SetCursor(t.Cursor()) // clamps to a valid row
	}
}

// scrollTable moves a table's cursor with the mouse wheel.
func scrollTable(t *table.Model, msg tea.MouseMsg) {
	if d := wheel(msg); d < 0 {
		t.MoveUp(1)
	} else if d > 0 {
		t.MoveDown(1)
	}
}
