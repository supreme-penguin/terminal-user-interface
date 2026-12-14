package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"terminal-user-interface/internal/tailscale"
)

// The frame must be exactly the window size, so the app fills the terminal.
func TestViewFillsWindow(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {120, 40}, {200, 60}, {60, 20}} {
		m := loaded(t, nil)
		next, _ := m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		out := next.(Model).View()
		if h := lipgloss.Height(out); h != size[1] {
			t.Errorf("%dx%d: height %d, want %d", size[0], size[1], h, size[1])
		}
		if w := lipgloss.Width(out); w != size[0] {
			t.Errorf("%dx%d: width %d, want %d", size[0], size[1], w, size[0])
		}
	}
}

// shift+tab must switch tabs even while a text field has focus.
func TestShiftTabLeavesTextField(t *testing.T) {
	fake := &tailscale.FakeRunner{}
	m := loaded(t, fake)
	for i := 0; i < 5; i++ { // Files
		m = press(t, m, tea.KeyMsg{Type: tea.KeyTab})
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyDown})  // focus the path field
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter}) // start editing it
	if !m.tabs[m.active].capturing() {
		t.Fatal("setup: Files should be capturing text")
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyShiftTab})
	if m.active != 4 {
		t.Fatalf("shift+tab from Files went to tab %d, want 4 (Preferences)", m.active)
	}
}

// Plain brackets switch tabs when no text field has focus, and are typed when one does.
func TestBracketsSwitchTabsOnlyOutsideFields(t *testing.T) {
	m := loaded(t, nil)
	m = press(t, m, runeKey(']'))
	if m.active != 1 {
		t.Fatalf("] should go to the next tab, active = %d", m.active)
	}
	m = press(t, m, runeKey('['))
	if m.active != 0 {
		t.Fatalf("[ should go to the previous tab, active = %d", m.active)
	}
	for i := 0; i < 5; i++ { // Files, then focus the path field and start typing
		m = press(t, m, tea.KeyMsg{Type: tea.KeyTab})
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyDown})
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	before := m.active
	m = press(t, m, runeKey('['))
	if m.active != before || !strings.Contains(m.tabs[m.active].(filesTab).paths.Value(), "[") {
		t.Fatalf("[ inside a text field must be typed, not switch tabs (active %d)", m.active)
	}
}
