package ui

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"terminal-user-interface/internal/tailscale"
)

// drain runs commands and feeds their messages back into Update until none
// are left. It never runs the polling tick, which would sleep.
func drain(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	if cmd == nil {
		return m
	}
	switch msg := cmd().(type) {
	case nil:
		return m
	case spinner.TickMsg, cursor.BlinkMsg:
		return m // timers re-arm themselves; stop here so tests do not sleep
	case tea.BatchMsg:
		for _, c := range msg {
			m = drain(t, m, c)
		}
		return m
	default:
		next, c := m.Update(msg)
		return drain(t, next.(Model), c)
	}
}

func press(t *testing.T, m Model, msg tea.KeyMsg) Model {
	t.Helper()
	next, cmd := m.Update(msg)
	return drain(t, next.(Model), cmd)
}

func prefsModel(t *testing.T, fake *tailscale.FakeRunner) Model {
	t.Helper()
	b, err := os.ReadFile("../tailscale/testdata/prefs.json")
	if err != nil {
		t.Fatal(err)
	}
	if fake.Responses == nil {
		fake.Responses = map[string]tailscale.Result{}
	}
	fake.Responses["get --json"] = tailscale.Result{Stdout: b}

	m := newTestModel(t, fake)
	next, cmd := m.Update(statusMsg{status: fixtureStatus(t)})
	m = drain(t, next.(Model), cmd)
	for i := 0; i < 4; i++ { // Dashboard -> Preferences
		m = press(t, m, tea.KeyMsg{Type: tea.KeyTab})
	}
	return m
}

// lastCallWithPrefix returns the most recent CLI call whose first argument is verb.
func lastCallWithPrefix(calls [][]string, verb string) []string {
	for i := len(calls) - 1; i >= 0; i-- {
		if len(calls[i]) > 0 && calls[i][0] == verb {
			return calls[i]
		}
	}
	return nil
}

func staged(m Model) map[string]string {
	return m.tabs[m.active].(prefsTab).staged
}

func down(t *testing.T, m Model, n int) Model {
	for i := 0; i < n; i++ {
		m = press(t, m, tea.KeyMsg{Type: tea.KeyDown})
	}
	return m
}

func TestPrefsLoadAndShowValues(t *testing.T) {
	m := prefsModel(t, &tailscale.FakeRunner{})
	out := m.View()
	for _, want := range []string{"Accept DNS", "on", "Hostname", "laptop"} {
		if !strings.Contains(out, want) {
			t.Errorf("prefs view missing %q:\n%s", want, out)
		}
	}
}

func TestToggleStagesReviewsAndApplies(t *testing.T) {
	fake := &tailscale.FakeRunner{Responses: map[string]tailscale.Result{
		"set --ssh=true": {},
	}}
	m := prefsModel(t, fake)
	m = down(t, m, 3)                               // SSH server row
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter}) // toggle: off -> on
	if !strings.Contains(m.View(), "unapplied") {
		t.Fatal("toggle should stage a change")
	}

	m = press(t, m, runeKey('a')) // review
	if m.modal == nil || !strings.Contains(m.modal.title, "Apply 1 change") {
		t.Fatalf("apply should open a confirmation, got %+v", m.modal)
	}
	if !strings.Contains(strings.Join(m.modal.lines, "\n"), "SSH server: off → on") {
		t.Errorf("diff missing from confirmation: %v", m.modal.lines)
	}

	m = press(t, m, runeKey('y'))
	if m.modal != nil {
		t.Fatal("confirming should close the modal")
	}
	if got := lastCallWithPrefix(fake.Calls, "set"); !reflect.DeepEqual(got, []string{"set", "--ssh=true"}) {
		t.Fatalf("CLI call = %v, want set --ssh=true", got)
	}
	if !strings.Contains(m.View(), "Applied 1 change") {
		t.Errorf("success not reported:\n%s", m.View())
	}
}

func TestRiskPromptRetriesOnlyAfterConsent(t *testing.T) {
	fake := &tailscale.FakeRunner{Responses: map[string]tailscale.Result{
		"set --ssh=true":                        {ExitCode: 1, Stderr: []byte("would drop SSH; use --accept-risk=lose-ssh")},
		"set --ssh=true --accept-risk=lose-ssh": {},
	}}
	m := prefsModel(t, fake)
	m = down(t, m, 3)
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	m = press(t, m, runeKey('a'))
	m = press(t, m, runeKey('y'))

	if m.modal == nil || !strings.Contains(m.modal.title, "SSH session") {
		t.Fatalf("risk prompt should be shown, got %+v", m.modal)
	}
	for _, c := range fake.Calls {
		if strings.Contains(strings.Join(c, " "), "accept-risk") {
			t.Fatal("must not retry with --accept-risk before the user agrees")
		}
	}

	m = press(t, m, runeKey('y'))
	if got := lastCallWithPrefix(fake.Calls, "set"); !reflect.DeepEqual(got, []string{"set", "--ssh=true", "--accept-risk=lose-ssh"}) {
		t.Fatalf("retry argv = %v", got)
	}
}

func TestDeclinedModalSendsNothing(t *testing.T) {
	fake := &tailscale.FakeRunner{}
	m := prefsModel(t, fake)
	before := len(fake.Calls)
	m = press(t, m, runeKey('x')) // disconnect asks first
	if m.modal == nil {
		t.Fatal("disconnect should open a confirmation")
	}
	m = press(t, m, runeKey('n'))
	if m.modal != nil {
		t.Fatal("n should close the modal")
	}
	if len(fake.Calls) != before {
		t.Fatalf("declined disconnect still ran: %v", fake.Calls[before:])
	}
}

func TestModalTakesQuitKeysAsCancel(t *testing.T) {
	m := prefsModel(t, &tailscale.FakeRunner{})
	m = press(t, m, runeKey('x'))
	_, cmd := m.Update(runeKey('q')) // q must not quit while a modal is open
	if cmd != nil {
		if _, quit := cmd().(tea.QuitMsg); quit {
			t.Fatal("q quit the app while a modal was open")
		}
	}
}

func TestTextEditTypesQWithoutQuitting(t *testing.T) {
	fake := &tailscale.FakeRunner{Responses: map[string]tailscale.Result{"set --hostname=laptopq": {}}}
	m := prefsModel(t, fake)
	m = down(t, m, 7) // Hostname row
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if !m.tabs[m.active].capturing() {
		t.Fatal("editing should mark the tab as capturing")
	}
	m = press(t, m, runeKey('q'))
	if !strings.Contains(m.tabs[m.active].(prefsTab).input.Value(), "laptopq") {
		t.Fatalf("q was not typed into the field: %q", m.tabs[m.active].(prefsTab).input.Value())
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.tabs[m.active].capturing() {
		t.Fatal("enter should finish editing")
	}
	if got := m.tabs[m.active].(prefsTab).staged["hostname"]; got != "laptopq" {
		t.Fatalf("staged hostname = %q", got)
	}
}

func TestEscDiscardsStagedChanges(t *testing.T) {
	m := prefsModel(t, &tailscale.FakeRunner{})
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter}) // toggle accept-dns
	if len(staged(m)) != 1 {
		t.Fatal("toggle should stage one change")
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	if len(staged(m)) != 0 {
		t.Fatalf("esc should discard staged changes, still have %v", staged(m))
	}
}
