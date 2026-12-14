package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"terminal-user-interface/internal/tailscale"
)

// transferMsg is the outcome of a file send or receive.
type transferMsg struct {
	op   string // "send" or "receive"
	out  string
	err  error
	done string // success line for the user
}

// filesTab sends files to a peer and receives files from the Taildrop inbox.
// The CLI does not report progress to the app, so a spinner shows that work
// is running and the outcome is shown when it finishes.
type filesTab struct {
	client *tailscale.Client
	keys   keyMap

	width, height int

	hosts []string // online peers, sorted
	host  int

	paths textinput.Model
	dir   textinput.Model

	focus   int     // 0 = peer, 1 = files, 2 = receive folder
	browser *picker // non-nil while choosing files or the receive folder
	editing bool    // a text field has focus and takes typed keys
	busy    bool
	spin    spinner.Model
	result  string
}

func newFiles(client *tailscale.Client, keys keyMap) filesTab {
	paths := newInput()
	paths.Placeholder = "press b to browse, or enter to type"
	paths.CharLimit = 0

	home, _ := os.UserHomeDir()
	dir := newInput()
	dir.SetValue(filepath.Join(home, "Downloads"))
	dir.CharLimit = 0

	sp := spinner.New(spinner.WithSpinner(spinner.Dot))
	return filesTab{client: client, keys: keys, paths: paths, dir: dir, spin: sp}
}

func (f filesTab) title() string { return "Files" }

func (f filesTab) help() []key.Binding {
	return []key.Binding{f.keys.Edit, f.keys.Send, f.keys.Browse, f.keys.Receive, f.keys.Move}
}

func (f filesTab) capturing() bool { return f.editing || f.browser != nil }

func (f filesTab) typingHelp() []key.Binding {
	if f.browser != nil {
		return f.browser.help(f.keys)
	}
	return nil
}

func (f filesTab) update(msg tea.Msg) (tab, tea.Cmd) {
	switch msg := msg.(type) {
	case statusMsg:
		if msg.err == nil {
			f.setHosts(msg.status)
		}
		return f, nil

	case spinner.TickMsg:
		if !f.busy {
			return f, nil
		}
		var cmd tea.Cmd
		f.spin, cmd = f.spin.Update(msg)
		return f, cmd

	case transferMsg:
		f.busy = false
		switch {
		case msg.err != nil:
			f.result = msg.op + " failed: " + describe(msg.err)
			return f, notifyError(f.result)
		default:
			f.result = msg.out // the list of received files, if any
			return f, notify(msg.done)
		}

	case tea.KeyMsg:
		if f.browser != nil {
			return f.onBrowseKey(msg)
		}
		if f.editing {
			return f.onEditKey(msg)
		}
		return f.onKey(msg)
	}
	return f, nil
}

func (f *filesTab) setHosts(s tailscale.Status) {
	var hosts []string
	for _, p := range s.Machines() {
		if p.Online {
			hosts = append(hosts, p.HostName)
		}
	}
	sort.Strings(hosts)
	// Keep the chosen peer selected when others come and go: files must not
	// end up going to a different machine than the one the user picked.
	chosen := ""
	if f.host < len(f.hosts) {
		chosen = f.hosts[f.host]
	}
	f.hosts, f.host = hosts, 0
	for i, h := range hosts {
		if h == chosen {
			f.host = i
		}
	}
}

func (f filesTab) onKey(msg tea.KeyMsg) (tab, tea.Cmd) {
	switch {
	case key.Matches(msg, f.keys.Up):
		if f.focus > 0 {
			f.focus--
		}
	case key.Matches(msg, f.keys.Down):
		if f.focus < 2 {
			f.focus++
		}
	case key.Matches(msg, f.keys.Edit):
		switch f.focus {
		case 0:
			f.stepHost(1)
		case 1:
			f.editing = true
			f.paths.Focus()
		case 2:
			f.editing = true
			f.dir.Focus()
			f.dir.CursorEnd()
		}
	case key.Matches(msg, f.keys.Next) && f.focus == 0:
		f.stepHost(1)
	case key.Matches(msg, f.keys.Prev) && f.focus == 0:
		f.stepHost(-1)
	case key.Matches(msg, f.keys.Browse):
		return f.browse(), nil
	case key.Matches(msg, f.keys.Send):
		return f.send()
	case key.Matches(msg, f.keys.Receive):
		return f.receive()
	}
	return f, nil
}

// stepHost selects the next or previous online peer, wrapping.
func (f *filesTab) stepHost(d int) {
	if n := len(f.hosts); n > 0 {
		f.host = (f.host + d + n) % n
		f.result = ""
	}
}

// browse opens the file browser for the focused row. From the peer row it
// chooses files, the usual next step.
func (f filesTab) browse() tab {
	if f.focus == 2 {
		f.browser = newPicker(expandHome(strings.TrimSpace(f.dir.Value())), true)
		return f
	}
	f.focus = 1
	start, _ := os.UserHomeDir()
	if typed := splitPaths(f.paths.Value()); len(typed) > 0 {
		start = filepath.Dir(expandHome(typed[len(typed)-1]))
	}
	f.browser = newPicker(start, false)
	return f
}

func (f filesTab) onBrowseKey(msg tea.KeyMsg) (tab, tea.Cmd) {
	var paths []string
	f.browser, paths = f.browser.handleKey(msg)
	if len(paths) == 0 {
		return f, nil
	}
	f.result = ""
	if f.focus == 2 {
		f.dir.SetValue(paths[0])
	} else {
		f.paths.SetValue(joinPaths(paths))
	}
	return f, nil
}

func (f filesTab) onEditKey(msg tea.KeyMsg) (tab, tea.Cmd) {
	if msg.Type == tea.KeyEnter || msg.Type == tea.KeyEsc {
		f.editing = false
		f.paths.Blur()
		f.dir.Blur()
		return f, nil
	}
	f.result = "" // it described the old input
	var cmd tea.Cmd
	if f.focus == 1 {
		f.paths, cmd = f.paths.Update(msg)
	} else {
		f.dir, cmd = f.dir.Update(msg)
	}
	return f, cmd
}

// send validates the inputs, then starts the copy in the background.
func (f filesTab) send() (tab, tea.Cmd) {
	if f.busy {
		return f, nil
	}
	if len(f.hosts) == 0 {
		f.result = "No online peers to send to."
		return f, nil
	}
	fields := splitPaths(f.paths.Value())
	if len(fields) == 0 {
		f.result = "Enter at least one file path."
		return f, nil
	}
	paths := make([]string, 0, len(fields))
	for _, p := range fields {
		p = expandHome(p)
		// An absolute path cannot be read as a flag by the CLI.
		if abs, err := filepath.Abs(p); err == nil {
			p = abs
		}
		if _, err := os.Stat(p); err != nil {
			f.result = fmt.Sprintf("Cannot read %s: %v", p, err)
			return f, nil
		}
		paths = append(paths, p)
	}

	host := f.hosts[f.host]
	client := f.client
	f.busy = true
	f.result = ""
	return f, tea.Batch(f.spin.Tick, func() tea.Msg {
		err := client.SendFiles(context.Background(), paths, host)
		return transferMsg{op: "send", err: err,
			done: fmt.Sprintf("Sent %s to %s.", plural(len(paths), "file"), host)}
	})
}

// receive moves inbox files into the chosen folder.
func (f filesTab) receive() (tab, tea.Cmd) {
	if f.busy {
		return f, nil
	}
	dir := expandHome(strings.TrimSpace(f.dir.Value()))
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		f.result = fmt.Sprintf("Receive folder %s does not exist.", dir)
		return f, nil
	}

	client := f.client
	f.busy = true
	f.result = ""
	return f, tea.Batch(f.spin.Tick, func() tea.Msg {
		out, err := client.ReceiveFiles(context.Background(), dir, "rename")
		return transferMsg{op: "receive", out: out, err: err,
			done: "Received files into " + dir + "."}
	})
}

func (f filesTab) view(_ snapshot) string {
	if f.browser != nil {
		return f.browser.view(f.width, f.height)
	}
	row := func(i int, label, value string) string {
		marker := "  "
		if f.focus == i {
			marker = styles.Selected.Render("› ")
		}
		return marker + styles.Label.Render(fmt.Sprintf("%-12s", label)) + value + "\n"
	}

	var b strings.Builder
	target := styles.Subtitle.Render("no online peers")
	if len(f.hosts) > 0 {
		target = styles.Value.Render(f.hosts[f.host])
		if n := len(f.hosts); n > 1 {
			target += styles.Subtitle.Render(fmt.Sprintf("  %d of %d, ←/→ to change", f.host+1, n))
		}
	}
	b.WriteString(row(0, "Send to", target))
	b.WriteString(row(1, "Files", f.paths.View()))
	b.WriteString(row(2, "Receive to", f.dir.View()))
	b.WriteString("\n")

	switch {
	case f.busy:
		b.WriteString(f.spin.View() + " working…")
	case f.result != "":
		b.WriteString(styles.Value.Render(f.result))
	default:
		b.WriteString(styles.Subtitle.Render("b browses for files · s sends them · g moves received files into the folder above."))
	}
	return strings.TrimRight(b.String(), "\n")
}

// expandHome replaces a leading ~ with the user's home directory.
func expandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, strings.TrimPrefix(p, "~"))
		}
	}
	return p
}

func (f filesTab) resize(width, height int) tab {
	f.width, f.height = width, height
	f.paths.Width = max(width-16, 8) // 16: marker, label, and cursor
	f.dir.Width = f.paths.Width
	return f
}
