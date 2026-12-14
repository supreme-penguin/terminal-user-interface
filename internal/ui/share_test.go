package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"terminal-user-interface/internal/tailscale"
)

const shareServeJSON = `{"Web":{"node.example.ts.net:443":{"Handlers":{"/":{"Proxy":"http://127.0.0.1:3000"}}}},
 "AllowFunnel":{"node.example.ts.net:443":true}}`

func shareModel(t *testing.T, fake *tailscale.FakeRunner, tabIndex int) Model {
	t.Helper()
	if fake.Responses == nil {
		fake.Responses = map[string]tailscale.Result{}
	}
	fake.Responses["serve status --json"] = tailscale.Result{Stdout: []byte(shareServeJSON)}
	fake.Responses["drive list"] = tailscale.Result{Stdout: []byte("docs  /home/u/Docs")}
	m := loaded(t, fake)
	for i := 0; i < tabIndex; i++ {
		m = press(t, m, tea.KeyMsg{Type: tea.KeyTab})
	}
	return m
}

func typeInto(t *testing.T, m Model, text string) Model {
	t.Helper()
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter}) // start editing the focused field
	for _, r := range text {
		m = press(t, m, runeKey(r))
	}
	return press(t, m, tea.KeyMsg{Type: tea.KeyEnter}) // finish
}

func TestServeShowsPublicFunnel(t *testing.T) {
	m := shareModel(t, &tailscale.FakeRunner{}, 7)
	if !strings.Contains(m.View(), "PUBLIC") || !strings.Contains(m.View(), "127.0.0.1:3000") {
		t.Errorf("serve view should flag the public funnel:\n%s", m.View())
	}
}

func TestFunnelNeedsConfirmationAndNeverRunsOnDecline(t *testing.T) {
	fake := &tailscale.FakeRunner{}
	m := shareModel(t, fake, 7)
	m = typeInto(t, m, "3000")
	before := len(fake.Calls)
	m = press(t, m, runeKey('f'))
	if m.modal == nil || !strings.Contains(m.modal.title, "PUBLIC") {
		t.Fatalf("funnel must ask first, got %+v", m.modal)
	}
	m = press(t, m, runeKey('n'))
	for _, c := range fake.Calls[before:] {
		if len(c) > 0 && c[0] == "funnel" {
			t.Fatal("declined funnel still ran")
		}
	}
}

func TestFunnelRunsAfterConfirmation(t *testing.T) {
	fake := &tailscale.FakeRunner{Responses: map[string]tailscale.Result{"funnel --bg 3000": {}}}
	m := shareModel(t, fake, 7)
	m = typeInto(t, m, "3000")
	m = press(t, m, runeKey('f'))
	for _, r := range "y300" { // y is typed, not a confirmation
		m = press(t, m, runeKey(r))
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.modal == nil || hasCall(fake.Calls, []string{"funnel", "--bg", "3000"}) {
		t.Fatal("funnel must not run until the port is typed exactly")
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	m = press(t, m, runeKey('f'))
	for _, r := range "3000" {
		m = press(t, m, runeKey(r))
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if !hasCall(fake.Calls, []string{"funnel", "--bg", "3000"}) {
		t.Fatalf("funnel not run; calls = %v", fake.Calls)
	}
}

func TestServeRejectsBadPortWithoutModal(t *testing.T) {
	fake := &tailscale.FakeRunner{}
	m := shareModel(t, fake, 7)
	m = typeInto(t, m, "http")
	m = press(t, m, runeKey('s'))
	if m.modal != nil {
		t.Fatal("bad port should not open a confirmation")
	}
	if !strings.Contains(m.View(), "Enter a port number") {
		t.Errorf("error not shown:\n%s", m.View())
	}
}

func TestDriveShareRunsAfterConfirmation(t *testing.T) {
	dir := t.TempDir()
	fake := &tailscale.FakeRunner{Responses: map[string]tailscale.Result{
		"drive share docs " + dir: {},
	}}
	m := shareModel(t, fake, 8)
	m = typeInto(t, m, "docs")
	m = press(t, m, tea.KeyMsg{Type: tea.KeyDown})
	m = typeInto(t, m, dir)
	m = press(t, m, runeKey('s'))
	if m.modal == nil {
		t.Fatalf("share should ask first; result: %v", m.tabs[m.active].(driveTab).result)
	}
	m = press(t, m, runeKey('y'))
	if !hasCall(fake.Calls, []string{"drive", "share", "docs", dir}) {
		t.Fatalf("share not run; calls = %v", fake.Calls)
	}
}

func TestDriveRejectsMissingFolder(t *testing.T) {
	fake := &tailscale.FakeRunner{}
	m := shareModel(t, fake, 8)
	m = typeInto(t, m, "docs")
	m = press(t, m, tea.KeyMsg{Type: tea.KeyDown})
	m = typeInto(t, m, "/no/such/folder/here")
	m = press(t, m, runeKey('s'))
	if m.modal != nil {
		t.Fatal("missing folder must not open a confirmation")
	}
	if !strings.Contains(m.View(), "is not a folder") {
		t.Errorf("error not shown:\n%s", m.View())
	}
}

func TestTabBarKeepsActiveTabVisibleWhenNarrow(t *testing.T) {
	m := shareModel(t, &tailscale.FakeRunner{}, 8) // Drive, the last tab
	m.width = 50
	bar := m.tabBarView()
	if !strings.Contains(bar, "Drive") || !strings.Contains(bar, "‹") {
		t.Errorf("narrow tab bar should keep Drive visible with a left marker: %q", bar)
	}
}
