package ui

import (
	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
)

// newInput returns a text field with a static cursor. A blinking cursor needs
// a timer per keystroke, which slows tests and adds redraws for no gain in a
// terminal form.
func newInput() textinput.Model {
	in := textinput.New()
	in.Prompt = ""
	in.Cursor.SetMode(cursor.CursorStatic)
	return in
}
