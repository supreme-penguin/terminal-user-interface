package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"terminal-user-interface/internal/tailscale"
)

const (
	paletteWidth = 60
	paletteRows  = 10
)

// paletteItem is one action. Choosing it opens its tab and then either
// presses the tab's own key or sends msg, so every action takes the same path,
// including its confirmation, as it does without the palette.
type paletteItem struct {
	label string
	hint  string      // the key that does the same, if there is one
	tab   int         // tab to open, or -1 to stay
	press *tea.KeyMsg // key to send
	msg   tea.Msg     // or message to send
}

// palette is the searchable list of everything the app can do. While it is
// open it takes all keys.
type palette struct {
	input  textinput.Model
	items  []paletteItem
	cursor int
}

// runCommandMsg asks the Commands tab to run one of its commands.
type runCommandMsg struct{ name string }

func newPalette(items []paletteItem) *palette {
	in := newInput()
	in.Placeholder = "type to search actions"
	in.Width = paletteWidth - 4
	in.Focus()
	return &palette{input: in, items: items}
}

// paletteItems lists the actions available now. They come from each tab's
// help, so a new keybinding appears here without further work.
func (m Model) paletteItems() []paletteItem {
	var items []paletteItem
	for i, t := range m.tabs {
		items = append(items, paletteItem{label: "Go to " + tabName(t), hint: string(rune('0' + (i+1)%10)), tab: i})
	}
	for i, t := range m.tabs {
		if t.capturing() {
			continue // its keys would be typed into the open field
		}
		for _, b := range t.help() {
			if press, ok := actionKey(b); ok {
				items = append(items, paletteItem{
					label: tabName(t) + ": " + b.Help().Desc, hint: b.Help().Key, tab: i, press: &press,
				})
			}
		}
		if _, ok := t.(commandsTab); ok {
			for _, c := range tailscale.ReadOnlyCommands {
				items = append(items, paletteItem{label: "Run " + c.Name, tab: i, msg: runCommandMsg{c.Name}})
			}
		}
	}
	if !m.tabs[m.active].capturing() {
		for _, b := range []key.Binding{m.keys.Refresh, m.keys.Help, m.keys.Quit} {
			if press, ok := actionKey(b); ok {
				items = append(items, paletteItem{label: "App: " + b.Help().Desc, hint: b.Help().Key, tab: -1, press: &press})
			}
		}
	}
	return items
}

// actionKey returns the key press for a single-letter binding. Other
// bindings (enter, esc, arrows, paging) depend on what is selected, so they
// are not offered as actions.
func actionKey(b key.Binding) (tea.KeyMsg, bool) {
	r := []rune(b.Keys()[0])
	if len(r) != 1 || r[0] == ' ' {
		return tea.KeyMsg{}, false
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: r}, true
}

// tabName is a tab's title without its count.
func tabName(t tab) string {
	name, _, _ := strings.Cut(t.title(), " (")
	return name
}

// matches returns the items that contain every typed word, in any order.
func (p palette) matches() []paletteItem {
	words := strings.Fields(strings.ToLower(p.input.Value()))
	var out []paletteItem
next:
	for _, it := range p.items {
		label := strings.ToLower(it.label)
		for _, w := range words {
			if !strings.Contains(label, w) {
				continue next
			}
		}
		out = append(out, it)
	}
	return out
}

// handleKey returns the palette to keep showing (nil once closed) and the
// item the user chose, if any. Letters are typed, so only the arrow keys move.
func (p palette) handleKey(msg tea.KeyMsg, keys keyMap) (*palette, *paletteItem) {
	list := p.matches()
	switch {
	case msg.Type == tea.KeyEsc, key.Matches(msg, keys.Palette) && msg.Type != tea.KeyRunes:
		return nil, nil
	case msg.Type == tea.KeyEnter:
		if p.cursor < len(list) {
			return nil, &list[p.cursor]
		}
	case msg.Type == tea.KeyUp:
		p.cursor = max(p.cursor-1, 0)
	case msg.Type == tea.KeyDown:
		p.cursor = max(min(p.cursor+1, len(list)-1), 0)
	default:
		before := p.input.Value()
		p.input, _ = p.input.Update(msg)
		if p.input.Value() != before {
			p.cursor = 0
		}
	}
	return &p, nil
}

// choose carries out a palette item.
func (m Model) choose(it paletteItem) (Model, tea.Cmd) {
	if it.tab >= 0 {
		m.active = it.tab
	}
	switch {
	case it.press != nil:
		return m.handleKey(*it.press)
	case it.msg != nil:
		return m.toActive(it.msg)
	}
	return m, nil
}

// view renders the palette within the given outer size. Its height does not
// change while typing, so the box does not jump.
func (p palette) view(maxW, maxH int) string {
	inner := max(min(paletteWidth, maxW-6), 10)
	rows := max(min(paletteRows, maxH-8), 1) // 8: frame, input, hint, and blanks
	list := p.matches()

	lines := []string{p.input.View(), ""}
	start, end := window(p.cursor, len(list), rows)
	for i := start; i < end; i++ {
		it := list[i]
		label := "  " + styles.Value.Render(it.label)
		if i == p.cursor {
			label = styles.Selected.Render("› " + it.label)
		}
		label = ansi.Truncate(label, inner-len(it.hint)-1, "…")
		gap := inner - lipgloss.Width(label) - lipgloss.Width(it.hint)
		lines = append(lines, label+strings.Repeat(" ", max(gap, 0))+styles.Subtitle.Render(it.hint))
	}
	if len(list) == 0 {
		lines = append(lines, styles.Subtitle.Render("Nothing matches."))
	}
	body := fit(strings.Join(lines, "\n"), inner, rows+2)
	hint := ansi.Truncate("enter: choose   ·   ↑/↓: move   ·   esc: close", inner, "…")
	return styles.Dialog.BorderForeground(colorPrimary).
		Render(body + "\n\n" + styles.Subtitle.Render(hint))
}
