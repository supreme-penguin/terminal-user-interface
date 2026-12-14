package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"terminal-user-interface/internal/tailscale"
)

// peersModel returns a loaded model with the Peers tab selected and "server" under the cursor.
func peersModel(t *testing.T) Model {
	t.Helper()
	m := loaded(t, &tailscale.FakeRunner{})
	m = press(t, m, tea.KeyMsg{Type: tea.KeyTab})
	return press(t, m, tea.KeyMsg{Type: tea.KeyDown}) // rows sorted: phone, server
}

func TestSSHStartsInteractiveSession(t *testing.T) {
	m := peersModel(t)
	_, cmd := m.Update(runeKey('s'))
	if cmd == nil {
		t.Fatal("s should hand the terminal to ssh (tea.ExecProcess)")
	}
}

func TestNCPromptTypesQAndRejectsBadPort(t *testing.T) {
	m := peersModel(t)
	m = press(t, m, runeKey('c')) // open the port prompt
	if !m.tabs[m.active].capturing() {
		t.Fatal("port prompt should capture typed keys")
	}
	m = press(t, m, runeKey('q')) // typed, not quit
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(m.View(), "invalid port") {
		t.Errorf("invalid port should be refused, got:\n%s", m.View())
	}
}

func TestNCPromptValidPortStartsSession(t *testing.T) {
	m := peersModel(t)
	m = press(t, m, runeKey('c'))
	for _, r := range "8080" {
		m = press(t, m, runeKey(r))
	}
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("a valid port should start nc via tea.ExecProcess")
	}
}

func TestRemoteSessionEndIsReported(t *testing.T) {
	m := peersModel(t)
	m = press(t, m, runeKey('c')) // prompt open
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	next, cmd := m.Update(remoteDoneMsg{op: "ssh"})
	next = drain(t, next.(Model), cmd)
	if !strings.Contains(next.(Model).View(), "ssh session ended") {
		t.Errorf("session end not reported:\n%s", next.(Model).View())
	}
}
