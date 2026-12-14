package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"terminal-user-interface/internal/tailscale"
)

func TestFocusGroupWrapsAndSkipsDisabled(t *testing.T) {
	g := newFocusGroup(3, 0)
	g.move(-1)
	if !g.is(2) {
		t.Errorf("should wrap to the last, got %d", g.active)
	}
	g.setDisabled(0, true)
	g.move(1)
	if !g.is(1) {
		t.Errorf("should skip the disabled control, got %d", g.active)
	}
	g.setDisabled(1, true)
	if !g.is(2) {
		t.Errorf("disabling the focused control should move on, got %d", g.active)
	}
	g.setDisabled(2, true)
	g.move(1) // must return
	if g.is(g.active) {
		t.Error("nothing has focus when all are disabled")
	}
}

func TestFocusNeverChangesWidth(t *testing.T) {
	b := button{label: "Go", danger: true}
	if lipgloss.Width(b.view(true)) != lipgloss.Width(b.view(false)) || b.view(true) == b.view(false) {
		t.Error("a focused button must differ without color and keep its width")
	}
	on, off := fieldRow(true, "Port", 10, "x"), fieldRow(false, "Port", 10, "x")
	if lipgloss.Width(on) != lipgloss.Width(off) || on == off {
		t.Error("a focused field must differ without color and keep its width")
	}
}

func TestListMenuStaysInItsPane(t *testing.T) {
	items := make([]listItem, 50)
	for i := range items {
		items[i] = listItem{text: strings.Repeat("wide ", 10), hint: "k"}
	}
	l := listMenu{cursor: 49}
	out := l.view(items, 20, 7, true)
	if lipgloss.Height(out) != 7 || lipgloss.Width(out) != 20 {
		t.Errorf("size %dx%d", lipgloss.Width(out), lipgloss.Height(out))
	}
	if !strings.Contains(out, "›") || !strings.Contains(out, "┃") {
		t.Errorf("cursor or scrollbar missing:\n%s", out)
	}
}

func TestDialogButtons(t *testing.T) {
	fake := &tailscale.FakeRunner{Responses: map[string]tailscale.Result{"down": {}}}
	m := loaded(t, fake)
	m = press(t, m, keyEnter) // the Dashboard button: Disconnect
	if m.modal == nil || !strings.Contains(m.View(), "[›Cancel‹]") {
		t.Fatalf("a dangerous dialog should start on Cancel:\n%s", m.View())
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyRight})
	m = press(t, m, keyEnter)
	if !hasCall(fake.Calls, []string{"down"}) {
		t.Fatal("Confirm button did not run the action")
	}
	if !strings.Contains(m.View(), "Disconnected.") {
		t.Error("outcome not shown")
	}
}

func TestDashboardOffersConnectWhenStopped(t *testing.T) {
	fake := &tailscale.FakeRunner{Responses: map[string]tailscale.Result{"up": {}}}
	m := loaded(t, fake)
	s := fixtureStatus(t)
	s.BackendState = "Stopped"
	m, _ = apply(t, m, statusMsg{status: s})
	m = press(t, m, keyEnter)
	press(t, m, keyEnter) // a plain dialog starts on Confirm
	if !hasCall(fake.Calls, []string{"up"}) {
		t.Fatalf("calls = %v", fake.Calls)
	}
}

func TestLogoutNeedsTypedWord(t *testing.T) {
	fake := &tailscale.FakeRunner{Responses: map[string]tailscale.Result{"logout": {}}}
	m := prefsModel(t, fake)
	m = press(t, m, runeKey('L'))
	m = press(t, m, runeKey('y'))
	m = press(t, m, keyEnter)
	if hasCall(fake.Calls, []string{"logout"}) {
		t.Fatal("y must not log out")
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyBackspace})
	m = typeText(t, m, "logout")
	press(t, m, keyEnter)
	if !hasCall(fake.Calls, []string{"logout"}) {
		t.Fatal("typing the word should log out")
	}
}

func TestDriveUnsharesTheSelectedShare(t *testing.T) {
	fake := &tailscale.FakeRunner{Responses: map[string]tailscale.Result{"drive unshare docs": {}}}
	m := shareModel(t, fake, 8)
	m = press(t, m, tea.KeyMsg{Type: tea.KeyUp}) // from Name to the list
	m = press(t, m, runeKey('U'))
	if m.modal == nil || !strings.Contains(m.modal.title, `"docs"`) || !strings.Contains(m.View(), "/home/u/Docs") {
		t.Fatalf("the dialog must name the share and its folder:\n%s", m.View())
	}
	press(t, m, runeKey('y'))
	if !hasCall(fake.Calls, []string{"drive", "unshare", "docs"}) {
		t.Fatalf("calls = %v", fake.Calls)
	}
}
