package ui

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"terminal-user-interface/internal/tailscale"
)

// hasCall reports whether the exact argv appears anywhere in calls.
func hasCall(calls [][]string, want []string) bool {
	for _, c := range calls {
		if reflect.DeepEqual(c, want) {
			return true
		}
	}
	return false
}

const accountsJSON = `[
 {"id":"dd88","nickname":"work","tailnet":"example.com","account":"alice@example.com","selected":true},
 {"id":"ab12","nickname":"home","tailnet":"home.example","account":"bob@example.com","selected":false}]`

func TestSendFilesToOnlinePeer(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(file, []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	fake := &tailscale.FakeRunner{Responses: map[string]tailscale.Result{
		"file cp --update-interval=0 " + file + " server:": {},
	}}
	m := newTestModel(t, fake)
	m = loaded(t, fake) // status sets the online peer list
	for i := 0; i < 5; i++ {
		m = press(t, m, tea.KeyMsg{Type: tea.KeyTab}) // Files
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter}) // edit the Files field
	f := m.tabs[m.active].(filesTab)
	f.paths.SetValue(file)
	m.tabs[m.active] = f
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter}) // finish editing
	m = press(t, m, runeKey('s'))

	if got := fake.Calls[len(fake.Calls)-1]; !reflect.DeepEqual(got, []string{"file", "cp", "--update-interval=0", file, "server:"}) {
		t.Fatalf("send argv = %v", got)
	}
	if !strings.Contains(m.View(), "Sent 1 file(s) to server") {
		t.Errorf("success not shown:\n%s", m.View())
	}
}

func TestSendMissingFileIsRefusedBeforeCLI(t *testing.T) {
	fake := &tailscale.FakeRunner{}
	m := loaded(t, fake)
	for i := 0; i < 5; i++ {
		m = press(t, m, tea.KeyMsg{Type: tea.KeyTab})
	}
	f := m.tabs[m.active].(filesTab)
	f.paths.SetValue("/definitely/not/here.txt")
	m.tabs[m.active] = f
	before := len(fake.Calls)
	m = press(t, m, runeKey('s'))
	if len(fake.Calls) != before {
		t.Fatal("missing file must not reach the CLI")
	}
	if !strings.Contains(m.View(), "Cannot read") {
		t.Errorf("error not shown:\n%s", m.View())
	}
}

func TestSwitchAccountNeedsConfirmation(t *testing.T) {
	fake := &tailscale.FakeRunner{Responses: map[string]tailscale.Result{
		"switch --list --json": {Stdout: []byte(accountsJSON)},
		"switch ab12":          {},
	}}
	m := loaded(t, fake)
	for i := 0; i < 6; i++ {
		m = press(t, m, tea.KeyMsg{Type: tea.KeyTab}) // Accounts
	}
	if !strings.Contains(m.View(), "work") {
		t.Fatalf("accounts not listed:\n%s", m.View())
	}

	m = press(t, m, tea.KeyMsg{Type: tea.KeyDown}) // home (not active)
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.modal == nil {
		t.Fatal("switching should ask first")
	}
	m = press(t, m, runeKey('n'))
	for _, c := range fake.Calls {
		if len(c) > 0 && c[0] == "switch" && len(c) == 2 {
			t.Fatal("declined switch still ran")
		}
	}

	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	m = press(t, m, runeKey('y'))
	if !hasCall(fake.Calls, []string{"switch", "ab12"}) {
		t.Fatalf("switch was not run; calls = %v", fake.Calls)
	}
}

func TestRemoveAccountNeedsConfirmation(t *testing.T) {
	fake := &tailscale.FakeRunner{Responses: map[string]tailscale.Result{
		"switch --list --json": {Stdout: []byte(accountsJSON)},
		"switch remove ab12":   {},
	}}
	m := loaded(t, fake)
	for i := 0; i < 6; i++ {
		m = press(t, m, tea.KeyMsg{Type: tea.KeyTab})
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyDown})
	m = press(t, m, runeKey('R'))
	if m.modal == nil {
		t.Fatal("remove should ask first")
	}
	m = press(t, m, runeKey('y'))
	if !hasCall(fake.Calls, []string{"switch", "remove", "ab12"}) {
		t.Fatalf("remove was not run; calls = %v", fake.Calls)
	}
}
