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

var keyCtrlP = tea.KeyMsg{Type: tea.KeyCtrlP}

func typeText(t *testing.T, m Model, s string) Model {
	t.Helper()
	for _, r := range s {
		m = press(t, m, runeKey(r))
	}
	return m
}

func TestPaletteOpensTabs(t *testing.T) {
	m := loaded(t, nil)
	m = press(t, m, keyCtrlP)
	m = typeText(t, m, "go drive")
	m = press(t, m, keyEnter)
	if m.palette != nil || m.tabs[m.active].title() != "Drive" {
		t.Fatalf("active tab = %s", m.tabs[m.active].title())
	}
}

// An action chosen from the palette still asks for confirmation.
func TestPaletteActionsKeepTheirConfirmation(t *testing.T) {
	fake := &tailscale.FakeRunner{}
	m := loaded(t, fake)
	m = press(t, m, runeKey(':'))
	m = typeText(t, m, "log out")
	m = press(t, m, keyEnter)
	if m.modal == nil || m.modal.confirmWord != "logout" {
		t.Fatal("log out must open its confirmation")
	}
	if hasCall(fake.Calls, []string{"logout"}) {
		t.Fatal("log out ran without confirmation")
	}
}

func TestPaletteRunsReadOnlyCommand(t *testing.T) {
	fake := &tailscale.FakeRunner{Responses: map[string]tailscale.Result{"version": {Stdout: []byte("9.9.9")}}}
	m := loaded(t, fake)
	m = press(t, m, keyCtrlP)
	m = typeText(t, m, "run version")
	m = press(t, m, keyEnter)
	if !strings.Contains(m.View(), "9.9.9") {
		t.Errorf("output not shown:\n%s", m.View())
	}
}

// With a field open, ":" is text, and ctrl+p offers no keys that the field would swallow.
func TestPaletteWhileTyping(t *testing.T) {
	m := loaded(t, nil)
	m = press(t, m, runeKey('8')) // Serve
	m = press(t, m, keyEnter)     // edit the port
	m = press(t, m, runeKey(':'))
	if m.palette != nil {
		t.Fatal(": must be typed into the field")
	}
	m = press(t, m, keyCtrlP)
	if m.palette == nil {
		t.Fatal("ctrl+p should open the palette from a field")
	}
	for _, it := range m.palette.items {
		if strings.HasPrefix(it.label, "Serve:") {
			t.Errorf("%q would be typed into the open field", it.label)
		}
	}
	m = press(t, m, keyEsc)
	if m.palette != nil {
		t.Error("esc should close the palette")
	}
}

func TestPeersFilterAndStableSelection(t *testing.T) {
	m := peersModel(t) // "server" selected
	status := fixtureStatus(t)
	status.Peer["nNEW"] = tailscale.Peer{ID: "nNEW", HostName: "aardvark", Online: true}
	m, _ = apply(t, m, statusMsg{status: status})
	if p, _ := m.tabs[1].(peersTab).selected(); p.HostName != "server" {
		t.Fatalf("a poll moved the selection to %q", p.HostName)
	}

	m = press(t, m, runeKey('/'))
	m = typeText(t, m, "android")
	m = press(t, m, keyEnter)
	if p, _ := m.tabs[1].(peersTab).selected(); p.HostName != "phone" {
		t.Fatalf("filter by OS selected %q", p.HostName)
	}
	if !strings.Contains(m.View(), "1 of 3") {
		t.Errorf("match count missing:\n%s", m.View())
	}
	m = press(t, m, keyEsc)
	if n := len(m.tabs[1].(peersTab).peers); n != 3 {
		t.Errorf("esc should clear the filter, %d shown", n)
	}
}

func TestPeersDetailSitsBesideTheTableWhenWide(t *testing.T) {
	m := sized(t, peersModel(t), 130, 30)
	for _, line := range strings.Split(m.View(), "\n") {
		if strings.Contains(line, "Address") && strings.Contains(line, "server") {
			return
		}
	}
	t.Errorf("table header and detail title should share a row:\n%s", m.View())
}

func TestExitNodeCanBeStoppedAndStarted(t *testing.T) {
	fake := &tailscale.FakeRunner{Responses: map[string]tailscale.Result{
		"set --exit-node=":           {},
		"set --exit-node=100.64.0.2": {},
	}}
	m := prefsModel(t, fake)
	m = down(t, m, 2)
	m = press(t, m, keyEnter) // stage shields-up; it must survive
	m = press(t, m, runeKey('3'))
	m = press(t, m, keyEnter)
	if m.modal == nil || !strings.Contains(m.modal.title, "Stop using server") {
		t.Fatalf("want a stop confirmation, got %+v", m.modal)
	}
	m = press(t, m, runeKey('y'))
	if !hasCall(fake.Calls, []string{"set", "--exit-node="}) {
		t.Fatalf("calls = %v", fake.Calls)
	}
	if m.pending() != 1 {
		t.Errorf("another tab's change dropped the staged one, pending = %d", m.pending())
	}

	s := fixtureStatus(t)
	p := s.Peer["nPEER1"]
	p.ExitNode = false
	s.Peer["nPEER1"] = p
	m, _ = apply(t, m, statusMsg{status: s})
	m = press(t, m, keyEnter)
	m = press(t, m, runeKey('y'))
	if !hasCall(fake.Calls, []string{"set", "--exit-node=100.64.0.2"}) {
		t.Fatalf("calls = %v", fake.Calls)
	}
}

func pickerTree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, d := range []string{"sub", ".secret"} {
		if err := os.Mkdir(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{"my photo.jpg", "notes.txt", ".hidden"} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestBrowseMarksFilesAndSendsThem(t *testing.T) {
	dir := pickerTree(t)
	photo, notes := filepath.Join(dir, "my photo.jpg"), filepath.Join(dir, "notes.txt")
	fake := &tailscale.FakeRunner{Responses: map[string]tailscale.Result{
		"file cp --update-interval=0 " + photo + " " + notes + " server:": {},
	}}
	m := loaded(t, fake)
	m = press(t, m, runeKey('6'))
	f := m.tabs[5].(filesTab)
	f.paths.SetValue(filepath.Join(dir, "x")) // browse starts beside the typed path
	m.tabs[5] = f

	m = press(t, m, runeKey('b'))
	if out := m.View(); !strings.Contains(out, "sub/") || strings.Contains(out, ".hidden") {
		t.Fatalf("browser should list the folder without hidden files:\n%s", out)
	}
	m = press(t, m, keyDown) // sub/ -> my photo.jpg
	m = press(t, m, tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}})
	m = press(t, m, keyDown) // notes.txt
	m = press(t, m, keyEnter)
	m = press(t, m, runeKey('s'))
	if !hasCall(fake.Calls, []string{"file", "cp", "--update-interval=0", photo, notes, "server:"}) {
		t.Fatalf("calls = %v", fake.Calls)
	}
}

func TestBrowseEscKeepsTheOldValue(t *testing.T) {
	m := loaded(t, nil)
	m = press(t, m, runeKey('6'))
	before := m.tabs[5].(filesTab).dir.Value()
	m = press(t, m, keyDown)
	m = press(t, m, keyDown) // receive folder
	m = press(t, m, runeKey('b'))
	m = press(t, m, keyEsc)
	got := m.tabs[5].(filesTab)
	if got.browser != nil || got.dir.Value() != before {
		t.Errorf("esc changed the folder to %q", got.dir.Value())
	}
}

func TestPickerFolderMode(t *testing.T) {
	dir := pickerTree(t)
	p := newPicker(filepath.Join(dir, "does", "not", "exist"), true)
	if p.dir != dir {
		t.Fatalf("should open the closest existing folder, got %s", p.dir)
	}
	p, _ = p.handleKey(keyDown)
	p, _ = p.handleKey(keyEnter) // open sub/
	_, got := p.handleKey(keyEnter)
	if want := []string{filepath.Join(dir, "sub")}; !reflect.DeepEqual(got, want) {
		t.Errorf("picked %v, want %v", got, want)
	}
}

func TestSplitAndJoinPaths(t *testing.T) {
	got := splitPaths(`a.txt "my photo.jpg"  'it is' one\ two`)
	if want := []string{"a.txt", "my photo.jpg", "it is", "one two"}; !reflect.DeepEqual(got, want) {
		t.Errorf("splitPaths = %q", got)
	}
	for _, paths := range [][]string{{"/a/b c"}, {`/q"uote`, `/back\slash`, "/it's"}, {"/plain"}} {
		if back := splitPaths(joinPaths(paths)); !reflect.DeepEqual(back, paths) {
			t.Errorf("round trip of %q = %q", paths, back)
		}
	}
}

func TestChosenPeerSurvivesPolls(t *testing.T) {
	m := loaded(t, nil) // "server" is the only online peer
	s := fixtureStatus(t)
	s.Peer["nNEW"] = tailscale.Peer{ID: "nNEW", HostName: "aardvark", Online: true}
	m, _ = apply(t, m, statusMsg{status: s})
	f := m.tabs[5].(filesTab)
	if f.hosts[f.host] != "server" {
		t.Fatalf("files would now go to %q", f.hosts[f.host])
	}
}
