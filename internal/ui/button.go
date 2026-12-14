package ui

import "strings"

// button is a labelled action pressed with enter while it has focus.
type button struct {
	label  string
	danger bool
}

// view draws the button on one line. Focus changes the brackets and the
// colors, never the width.
func (b button) view(focused bool) string {
	if !focused {
		return styles.Button.Render("[ " + b.label + " ]")
	}
	style := styles.ButtonFocused
	if b.danger {
		style = styles.ButtonDanger
	}
	return style.Render("[›" + b.label + "‹]")
}

// buttonRow draws buttons side by side; focus says which one is active.
func buttonRow(buttons []button, focus focusGroup) string {
	out := make([]string, len(buttons))
	for i, b := range buttons {
		out[i] = b.view(focus.is(i))
	}
	return strings.Join(out, "  ")
}
