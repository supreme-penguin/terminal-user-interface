package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"terminal-user-interface/internal/tailscale"
)

func commandsModel(t *testing.T, fake *tailscale.FakeRunner) Model {
	t.Helper()
	m := loaded(t, fake)
	for i := 0; i < 9; i++ { // Dashboard -> Commands
		m = press(t, m, tea.KeyMsg{Type: tea.KeyTab})
	}
	return m
}

func TestPaletteFilterNarrowsList(t *testing.T) {
	m := commandsModel(t, &tailscale.FakeRunner{})
	m = press(t, m, runeKey('/'))
	if !m.tabs[m.active].capturing() {
		t.Fatal("/ should start a filter")
	}
	for _, r := range "lock" {
		m = press(t, m, runeKey(r))
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	view := m.View()
	if !strings.Contains(view, "lock status") || strings.Contains(view, "netcheck") {
		t.Errorf("filter should show only lock commands:\n%s", view)
	}
}

func TestPaletteRunsReadOnlyCommandAndKeepsNonZeroOutput(t *testing.T) {
	fake := &tailscale.FakeRunner{Responses: map[string]tailscale.Result{
		"exit-node list": {ExitCode: 1, Stdout: []byte("no exit nodes found\n")},
	}}
	m := commandsModel(t, fake)
	m = press(t, m, runeKey('/'))
	for _, r := range "exit-node" {
		m = press(t, m, runeKey(r))
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter}) // stop filtering
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter}) // run the first match
	if !hasCall(fake.Calls, []string{"exit-node", "list"}) {
		t.Fatalf("command not run; calls = %v", fake.Calls)
	}
	view := m.View()
	if !strings.Contains(view, "no exit nodes found") || !strings.Contains(view, "exit status 1") {
		t.Errorf("output and exit status should be shown:\n%s", view)
	}
}
