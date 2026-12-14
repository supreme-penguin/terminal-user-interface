package ui

import (
	"os"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"terminal-user-interface/internal/tailscale"
)

func runeKey(r rune) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}} }

func newTestModel(t *testing.T, fake *tailscale.FakeRunner) Model {
	t.Helper()
	if fake == nil {
		fake = &tailscale.FakeRunner{}
	}
	m := New(&tailscale.Client{Runner: fake})
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	return next.(Model)
}

// apply runs one message through Update and returns the new model and command.
func apply(t *testing.T, m Model, msg tea.Msg) (Model, tea.Cmd) {
	t.Helper()
	next, cmd := m.Update(msg)
	return next.(Model), cmd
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

// loaded returns a model whose first status poll has completed, including the
// follow-up commands that status triggers (preferences and account fetches).
func loaded(t *testing.T, fake *tailscale.FakeRunner) Model {
	t.Helper()
	m := newTestModel(t, fake)
	next, cmd := m.Update(statusMsg{status: fixtureStatus(t)})
	return drain(t, next.(Model), cmd)
}

func TestQuitKeysReturnQuit(t *testing.T) {
	m := newTestModel(t, nil)
	for _, k := range []tea.KeyMsg{runeKey('q'), {Type: tea.KeyCtrlC}} {
		_, cmd := apply(t, m, k)
		if cmd == nil {
			t.Fatalf("key %q: want quit command", k.String())
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatalf("key %q: command did not quit", k.String())
		}
	}
}

func TestHelpToggles(t *testing.T) {
	m := newTestModel(t, nil)
	m, _ = apply(t, m, runeKey('?'))
	if !m.showFullHelp {
		t.Fatal("? should expand help")
	}
	m, _ = apply(t, m, runeKey('?'))
	if m.showFullHelp {
		t.Fatal("second ? should collapse help")
	}
}

func TestTabCyclingWraps(t *testing.T) {
	m := newTestModel(t, nil)
	n := len(m.tabs)
	for i := 0; i < n; i++ {
		m, _ = apply(t, m, tea.KeyMsg{Type: tea.KeyTab})
	}
	if m.active != 0 {
		t.Fatalf("after %d tabs active = %d, want 0", n, m.active)
	}
	m, _ = apply(t, m, tea.KeyMsg{Type: tea.KeyShiftTab})
	if m.active != n-1 {
		t.Fatalf("shift+tab from 0 = %d, want %d", m.active, n-1)
	}
}

func TestDashboardRendersSummary(t *testing.T) {
	m := loaded(t, nil)
	out := m.View()
	for _, want := range []string{"Running", "laptop.example.ts.net", "100.64.0.1", "example.ts.net", "1 of 2"} {
		if !strings.Contains(out, want) {
			t.Errorf("dashboard missing %q", want)
		}
	}
}

func TestErrorShowsKindAndHint(t *testing.T) {
	m := newTestModel(t, nil)
	m, _ = apply(t, m, statusMsg{err: &tailscale.Error{Kind: tailscale.KindDaemonDown, Args: []string{"status"}}})
	out := m.View()
	if !strings.Contains(out, "daemon down") || !strings.Contains(out, "tailscaled") {
		t.Errorf("error view missing kind or hint:\n%s", out)
	}
}

func TestFailedPollKeepsLastKnownState(t *testing.T) {
	m := loaded(t, nil)
	m, _ = apply(t, m, statusMsg{err: &tailscale.Error{Kind: tailscale.KindTimeout}})
	out := m.View()
	if !strings.Contains(out, "timeout") || !strings.Contains(out, "last known state") {
		t.Errorf("expected error plus last known state:\n%s", out)
	}
}

func TestPeersTableListsPeers(t *testing.T) {
	m := loaded(t, nil)
	m, _ = apply(t, m, tea.KeyMsg{Type: tea.KeyTab}) // Peers
	out := m.View()
	for _, want := range []string{"server", "phone", "100.64.0.2"} {
		if !strings.Contains(out, want) {
			t.Errorf("peers view missing %q", want)
		}
	}
}

func TestPingSelectedPeerShowsResult(t *testing.T) {
	fake := &tailscale.FakeRunner{Responses: map[string]tailscale.Result{
		"ping --c 3 --timeout 2s 100.64.0.2": {Stdout: []byte(
			"pong from server (100.64.0.2) via DERP(lhr) in 40ms\n" +
				"pong from server (100.64.0.2) via 203.0.113.5:41641 in 3ms\n")},
	}}
	m := loaded(t, fake)
	m, _ = apply(t, m, tea.KeyMsg{Type: tea.KeyTab})  // Peers
	m, _ = apply(t, m, tea.KeyMsg{Type: tea.KeyDown}) // rows are sorted: phone, then server
	m, cmd := apply(t, m, runeKey('p'))
	if cmd == nil {
		t.Fatal("p should start a ping")
	}
	m, _ = apply(t, m, cmd())
	out := m.View()
	if !strings.Contains(out, "2/2 replies") || !strings.Contains(out, "direct") {
		t.Errorf("ping result not shown:\n%s", out)
	}
}

func TestNetcheckRunsOnKey(t *testing.T) {
	fake := &tailscale.FakeRunner{Responses: map[string]tailscale.Result{
		"netcheck --format=json": {Stdout: []byte(`# Warning: unstable
{"UDP": true, "IPv4": true, "IPv6": false, "PreferredDERP": 6, "RegionLatency": {"6": 12000000}}`)},
	}}
	m := newTestModel(t, fake)
	for i := 0; i < 3; i++ { // Peers, Exit nodes, Diagnostics
		m, _ = apply(t, m, tea.KeyMsg{Type: tea.KeyTab})
	}
	m, cmd := apply(t, m, runeKey('n'))
	if cmd == nil {
		t.Fatal("n should run netcheck")
	}
	m, _ = apply(t, m, cmd())
	out := m.View()
	if !strings.Contains(out, "region 6") || !strings.Contains(out, "UDP") {
		t.Errorf("netcheck result not shown:\n%s", out)
	}
}

func TestHumanBytesAndAgo(t *testing.T) {
	if got := humanBytes(2048); got != "2.0 KiB" {
		t.Errorf("humanBytes(2048) = %q", got)
	}
	if got := ago(time.Time{}); got != "-" {
		t.Errorf("ago(zero) = %q", got)
	}
	if got := ago(time.Now().Add(-5 * time.Minute)); got != "5 min ago" {
		t.Errorf("ago(5m) = %q", got)
	}
}
