package ui

import (
	"errors"
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"terminal-user-interface/internal/tailscale"
)

func newTestModel(t *testing.T) Model {
	t.Helper()
	m := New(&tailscale.Client{Runner: &tailscale.FakeRunner{}})
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	return next.(Model)
}

func sendKey(t *testing.T, m Model, k tea.KeyMsg) Model {
	t.Helper()
	next, _ := m.Update(k)
	return next.(Model)
}

func fixtureStatus(t *testing.T) tailscale.Status {
	t.Helper()
	b, err := os.ReadFile("../tailscale/testdata/status.json")
	if err != nil {
		t.Fatal(err)
	}
	s, err := tailscale.ParseStatus(b)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestQuitKeysReturnQuitCmd(t *testing.T) {
	m := newTestModel(t)
	for _, k := range []tea.KeyMsg{{Type: tea.KeyRunes, Runes: []rune("q")}, {Type: tea.KeyCtrlC}} {
		_, cmd := m.Update(k)
		if cmd == nil {
			t.Fatalf("key %q: want tea.Quit command, got nil", k.String())
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatalf("key %q: command did not quit", k.String())
		}
	}
}

func TestHelpToggles(t *testing.T) {
	m := newTestModel(t)
	m = sendKey(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")})
	if !m.showFullHelp {
		t.Fatal("? should expand help")
	}
	m = sendKey(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")})
	if m.showFullHelp {
		t.Fatal("second ? should collapse help")
	}
}

func TestTabCyclingWrapsAround(t *testing.T) {
	m := newTestModel(t)
	// Only one tab exists in v0.2.0, so cycling must stay on it without panicking.
	m = sendKey(t, m, tea.KeyMsg{Type: tea.KeyTab})
	m = sendKey(t, m, tea.KeyMsg{Type: tea.KeyShiftTab})
	if m.active != 0 {
		t.Fatalf("active = %d, want 0", m.active)
	}
}

func TestStatusRendersTailnetSummary(t *testing.T) {
	m := newTestModel(t)
	next, _ := m.Update(statusMsg{status: fixtureStatus(t)})
	out := next.(Model).View()
	for _, want := range []string{"Running", "laptop.example.ts.net", "100.64.0.1", "example.ts.net", "1 of 2"} {
		if !strings.Contains(out, want) {
			t.Errorf("view missing %q", want)
		}
	}
}

func TestErrorShowsKindAndHint(t *testing.T) {
	m := newTestModel(t)
	err := &tailscale.Error{Kind: tailscale.KindDaemonDown, Args: []string{"status"}}
	next, _ := m.Update(statusMsg{err: err})
	out := next.(Model).View()
	if !strings.Contains(out, "daemon down") || !strings.Contains(out, "tailscaled") {
		t.Errorf("error view missing kind or hint:\n%s", out)
	}
}

func TestPlainErrorIsShown(t *testing.T) {
	d := newDashboard(nil)
	d.loaded = true
	got := d.view(80)
	if got == "" {
		t.Fatal("loaded dashboard should render something")
	}
	d.err = errors.New("boom")
	if !strings.Contains(d.view(80), "boom") {
		t.Error("plain error text not shown")
	}
}

func TestFetchUsesClient(t *testing.T) {
	fake := &tailscale.FakeRunner{Responses: map[string]tailscale.Result{
		"status --json": {Stdout: []byte(`{"BackendState":"Running"}`)},
	}}
	d := newDashboard(&tailscale.Client{Runner: fake})
	msg := d.fetch()().(statusMsg)
	if msg.err != nil || msg.status.BackendState != "Running" {
		t.Fatalf("fetch result: %+v", msg)
	}
}
