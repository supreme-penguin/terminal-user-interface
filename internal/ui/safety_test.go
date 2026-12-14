package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"terminal-user-interface/internal/tailscale"
)

var (
	keyEnter = tea.KeyMsg{Type: tea.KeyEnter}
	keyEsc   = tea.KeyMsg{Type: tea.KeyEsc}
	keyTab   = tea.KeyMsg{Type: tea.KeyTab}
	keyDown  = tea.KeyMsg{Type: tea.KeyDown}
)

func TestQuitWarnsAboutStagedChanges(t *testing.T) {
	m := prefsModel(t, &tailscale.FakeRunner{})
	m = press(t, m, keyEnter) // stage one change
	if !strings.Contains(m.View(), "Preferences (1)") {
		t.Error("the tab title should count staged changes")
	}
	m = press(t, m, keyTab) // the warning applies from any tab
	m = press(t, m, runeKey('q'))
	if m.modal == nil || !strings.Contains(m.modal.title, "Quit without applying 1 change") {
		t.Fatalf("q should warn first, got %+v", m.modal)
	}
	_, cmd := m.Update(runeKey('y'))
	if cmd == nil {
		t.Fatal("y should quit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("y should quit")
	}
}

func TestEnterCancelsDangerModal(t *testing.T) {
	fake := &tailscale.FakeRunner{}
	m := prefsModel(t, fake)
	m = press(t, m, runeKey('L'))
	m = press(t, m, keyEnter)
	if m.modal != nil {
		t.Error("enter should close the dialog")
	}
	if hasCall(fake.Calls, []string{"logout"}) {
		t.Fatal("enter must not confirm a destructive action")
	}
}

func TestServeResetNeedsTypedWord(t *testing.T) {
	fake := &tailscale.FakeRunner{Responses: map[string]tailscale.Result{"serve reset": {}}}
	m := shareModel(t, fake, 7)
	m = press(t, m, runeKey('X'))
	if !strings.Contains(m.View(), "https://node.example.ts.net:443/") {
		t.Errorf("reset should name what it removes:\n%s", m.View())
	}
	m = press(t, m, keyEnter)
	if hasCall(fake.Calls, []string{"serve", "reset"}) {
		t.Fatal("reset ran without the typed word")
	}
	for _, r := range "reset" {
		m = press(t, m, runeKey(r))
	}
	press(t, m, keyEnter)
	if !hasCall(fake.Calls, []string{"serve", "reset"}) {
		t.Fatal("reset did not run after typing the word")
	}
}

// The table cuts cells without understanding ANSI codes, so a styled cell
// loses its text on a color terminal.
func TestTableCellsArePlainText(t *testing.T) {
	m := loaded(t, nil)
	rows := m.tabs[1].(peersTab).table.Rows()
	rows = append(rows, m.tabs[2].(exitNodesTab).table.Rows()...)
	for _, row := range rows {
		for _, cell := range row {
			if strings.Contains(cell, "\x1b") {
				t.Errorf("styled table cell %q", cell)
			}
		}
	}
}

func TestInfrastructurePeersAreHidden(t *testing.T) {
	m := loaded(t, nil)
	if !strings.Contains(m.View(), "1 of 2") {
		t.Error("dashboard should not count funnel ingress nodes")
	}
	m = press(t, m, keyTab)
	if strings.Contains(m.View(), "funnel-ingress-node") {
		t.Error("peers should not list funnel ingress nodes")
	}
}

// A tab that failed to load during an outage loads once the daemon is back.
func TestTabsReloadWhenDaemonRecovers(t *testing.T) {
	fake := &tailscale.FakeRunner{Responses: map[string]tailscale.Result{}}
	m := newTestModel(t, fake)
	next, cmd := m.Update(statusMsg{err: &tailscale.Error{Kind: tailscale.KindDaemonDown}})
	m = drain(t, next.(Model), cmd)
	if m.tabs[6].(accountsTab).err == nil {
		t.Fatal("setup: accounts should have failed")
	}
	fake.Responses["switch --list --json"] = tailscale.Result{Stdout: []byte(accountsJSON)}
	next, cmd = m.Update(statusMsg{status: fixtureStatus(t)})
	m = drain(t, next.(Model), cmd)
	if got := m.tabs[6].(accountsTab); got.err != nil || len(got.accounts) != 2 {
		t.Fatalf("accounts did not reload: %+v", got.err)
	}
}

func TestPrefsShowsWhyLoadingFailed(t *testing.T) {
	m := loaded(t, &tailscale.FakeRunner{Errors: map[string]error{
		"get --json": &tailscale.Error{Kind: tailscale.KindPermission},
	}})
	for i := 0; i < 4; i++ {
		m = press(t, m, keyTab)
	}
	if strings.Contains(m.View(), "Loading") {
		t.Errorf("a failed read should not look like loading:\n%s", m.View())
	}
}

func TestFilterEscKeepsTextThenClears(t *testing.T) {
	m := commandsModel(t, &tailscale.FakeRunner{})
	m = press(t, m, runeKey('/'))
	for _, r := range "lock" {
		m = press(t, m, runeKey(r))
	}
	m = press(t, m, keyEsc)
	if got := m.tabs[m.active].(commandsTab); got.filter.Value() != "lock" || got.capturing() {
		t.Fatalf("first esc should only stop typing, filter = %q", got.filter.Value())
	}
	m = press(t, m, keyEsc)
	if got := m.tabs[m.active].(commandsTab).filter.Value(); got != "" {
		t.Fatalf("second esc should clear, filter = %q", got)
	}
}

func TestNetcheckShowsRegionNames(t *testing.T) {
	fake := &tailscale.FakeRunner{Responses: map[string]tailscale.Result{
		"netcheck --format=json": {Stdout: []byte(`{"UDP": true, "PreferredDERP": 1, "RegionLatency": {"1": 12000000}}`)},
		"debug derp-map":         {Stdout: []byte(`{"Regions": {"1": {"RegionID": 1, "RegionName": "New York City"}}}`)},
	}}
	m := loaded(t, fake)
	for i := 0; i < 3; i++ {
		m = press(t, m, keyTab)
	}
	m = press(t, m, runeKey('n'))
	if !strings.Contains(m.View(), "New York City") {
		t.Errorf("region name missing:\n%s", m.View())
	}
}
