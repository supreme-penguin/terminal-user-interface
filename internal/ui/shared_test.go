package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"terminal-user-interface/internal/tailscale"
)

func sized(t *testing.T, m Model, w, h int) Model {
	t.Helper()
	m, _ = apply(t, m, tea.WindowSizeMsg{Width: w, Height: h})
	return m
}

func checkFills(t *testing.T, name string, m Model, w, h int) {
	t.Helper()
	out := m.View()
	if got := lipgloss.Height(out); got != h {
		t.Errorf("%s at %dx%d: height %d", name, w, h, got)
	}
	for i, line := range strings.Split(out, "\n") {
		if got := lipgloss.Width(line); got > w {
			t.Errorf("%s at %dx%d: row %d is %d wide", name, w, h, i, got)
		}
	}
}

// Every tab, with and without a dialog or toast, must stay inside the window.
func TestEveryTabFitsTheWindow(t *testing.T) {
	for _, size := range [][2]int{{60, 20}, {80, 24}, {160, 50}} {
		m := sized(t, loaded(t, nil), size[0], size[1])
		for i := range m.tabs {
			m.active = i
			checkFills(t, m.tabs[i].title(), m, size[0], size[1])
		}
		open := press(t, m, keyCtrlP)
		checkFills(t, "palette", open, size[0], size[1])
		open = press(t, press(t, m, runeKey('6')), runeKey('b'))
		checkFills(t, "browser", open, size[0], size[1])
		lines := make([]string, 60)
		for i := range lines {
			lines[i] = fmt.Sprintf("a fairly long line about address number %d that is going away", i)
		}
		m, _ = apply(t, m, openModalMsg{m: &modal{title: "Many lines?", lines: lines, danger: true}})
		checkFills(t, "dialog", m, size[0], size[1])
		if out := m.View(); !strings.Contains(out, "y: confirm") || !strings.Contains(out, "more lines") {
			t.Errorf("a long dialog must keep its keys visible:\n%s", out)
		}
		m, _ = apply(t, m, toastMsg{text: strings.Repeat("long message ", 20), bad: true})
		checkFills(t, "toast", m, size[0], size[1])
	}
}

func TestNumberKeysJumpToTabs(t *testing.T) {
	m := loaded(t, nil)
	m = press(t, m, runeKey('5'))
	if m.active != 4 {
		t.Errorf("5 went to tab %d, want 4", m.active)
	}
	m = press(t, m, runeKey('0'))
	if m.active != 9 {
		t.Errorf("0 went to tab %d, want 9", m.active)
	}
	m = press(t, m, runeKey('/'))
	m = press(t, m, runeKey('1'))
	if m.active != 9 {
		t.Error("a digit typed in a field must not switch tabs")
	}
}

func TestToastShowsOnAnyTabAndExpires(t *testing.T) {
	m := loaded(t, nil)
	next, cmd := m.Update(transferMsg{op: "send", done: "Sent 1 file to server."})
	m = drain(t, next.(Model), cmd)
	if !strings.Contains(m.View(), "Sent 1 file to server.") {
		t.Fatal("the Dashboard should show the outcome of a transfer")
	}
	if live := liveToasts(m.toasts, time.Now().Add(toastGood+time.Second)); len(live) != 0 {
		t.Error("toast did not expire")
	}
	m = press(t, m, keyEsc)
	if len(m.toasts) != 0 {
		t.Error("esc should dismiss toasts")
	}
}

func TestToastsAreCappedAndDeduplicated(t *testing.T) {
	var list []toast
	now := time.Now()
	for i := 0; i < 10; i++ {
		list = addToast(list, toastMsg{text: fmt.Sprint(i)}, now)
	}
	if len(list) != maxToasts {
		t.Errorf("%d toasts, want %d", len(list), maxToasts)
	}
	list = addToast(list, toastMsg{text: "9"}, now)
	if len(list) != maxToasts || list[len(list)-1].text != "9" {
		t.Errorf("repeat should not stack: %+v", list)
	}
}

func TestLongCommandOutputScrolls(t *testing.T) {
	var lines []string
	for i := 1; i <= 200; i++ {
		lines = append(lines, fmt.Sprintf("line-%d.", i))
	}
	fake := &tailscale.FakeRunner{Responses: map[string]tailscale.Result{
		"status": {Stdout: []byte(strings.Join(lines, "\n"))},
	}}
	m := sized(t, commandsModel(t, fake), 80, 24)
	m = press(t, m, keyEnter)
	if out := m.View(); !strings.Contains(out, "line-1.") || strings.Contains(out, "line-200.") {
		t.Fatalf("output should start at the top:\n%s", out)
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnd})
	if !strings.Contains(m.View(), "line-200.") {
		t.Errorf("end should show the last line:\n%s", m.View())
	}
	m, _ = apply(t, m, tea.MouseMsg{Button: tea.MouseButtonWheelUp})
	if strings.Contains(m.View(), "line-200.") {
		t.Error("the wheel should scroll up")
	}
}

func TestRunningCommandCanBeCancelled(t *testing.T) {
	m := commandsModel(t, &tailscale.FakeRunner{})
	m, _ = apply(t, m, keyEnter) // started, result not delivered yet
	m, _ = apply(t, m, keyEsc)
	m, _ = apply(t, m, cmdResultMsg{name: "status", err: &tailscale.Error{Kind: tailscale.KindTimeout}})
	if !strings.Contains(m.View(), "status was cancelled") {
		t.Errorf("cancel not reported:\n%s", m.View())
	}
}

func TestStatusBarShowsStateOnEveryTab(t *testing.T) {
	m := loaded(t, nil)
	m = press(t, m, runeKey('6'))
	if out := m.View(); !strings.Contains(out, "● connected") || !strings.Contains(out, "exit via server") {
		t.Errorf("status bar missing:\n%s", out)
	}
	m, _ = apply(t, m, statusMsg{err: &tailscale.Error{Kind: tailscale.KindDaemonDown}})
	if !strings.Contains(m.View(), "✕ daemon down") {
		t.Errorf("failure missing from the status bar:\n%s", m.View())
	}
}

func TestExpandTabsKeepsColumns(t *testing.T) {
	if got := expandTabs("ab\tc\nabcd\tc"); got != "ab      c\nabcd    c" {
		t.Errorf("expandTabs = %q", got)
	}
}

func TestOverlayKeepsSurroundings(t *testing.T) {
	if got := overlay("aaaaaa\nbbbbbb", "XX", 2, 1); got != "aaaaaa\nbbXXbb" {
		t.Errorf("overlay = %q", got)
	}
}
