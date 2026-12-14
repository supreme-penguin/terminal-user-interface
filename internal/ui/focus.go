package ui

import (
	"fmt"
)

// focusGroup tracks which of a fixed set of controls has focus. It wraps at
// both ends and skips disabled controls.
type focusGroup struct {
	active   int
	count    int
	disabled map[int]bool
}

func newFocusGroup(count, active int) focusGroup {
	return focusGroup{count: count, active: active}
}

func (g focusGroup) is(i int) bool { return g.active == i && !g.disabled[i] }

// move goes d steps (1 or -1) to the next enabled control. With none enabled
// it stays where it is.
func (g *focusGroup) move(d int) {
	for i, n := 0, g.active; i < g.count; i++ {
		n = (n + d + g.count) % g.count
		if !g.disabled[n] {
			g.active = n
			return
		}
	}
}

func (g *focusGroup) set(i int) {
	if i >= 0 && i < g.count && !g.disabled[i] {
		g.active = i
	}
}

// setDisabled changes whether a control can have focus. If it has focus when
// disabled, the next enabled one gets it.
func (g *focusGroup) setDisabled(i int, off bool) {
	next := map[int]bool{i: off}
	for k, v := range g.disabled {
		if k != i {
			next[k] = v
		}
	}
	g.disabled = next
	if off && g.active == i {
		g.move(1)
	}
}

// fieldRow draws one labelled control. Focus shows as a marker and a bright
// label, so it is visible without color, and never changes the width.
func fieldRow(focused bool, label string, width int, value string) string {
	marker, style := "  ", styles.Label
	if focused {
		marker, style = styles.Selected.Render("› "), styles.Selected
	}
	return marker + style.Render(fmt.Sprintf("%-*s", width, label)) + value
}
