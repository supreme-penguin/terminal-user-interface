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

	hosts []string // online peers, sorted
	host  int

	paths textinput.Model
	dir   textinput.Model

	focus   int  // 0 = peer, 1 = files, 2 = receive folder
	editing bool // a text field has focus and takes typed keys
	busy    bool
	spin    spinner.Model
	result  string
}

func newFiles(client *tailscale.Client, keys keyMap) filesTab {
	paths := newInput()
	paths.Placeholder = "file1.txt photo.jpg"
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
	return []key.Binding{f.keys.Move, f.keys.Edit, f.keys.Send, f.keys.Receive}
}

func (f filesTab) capturing() bool { return f.editing }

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
	f.hosts = hosts
	if f.host >= len(hosts) {
		f.host = 0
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
			if len(f.hosts) > 0 {
				f.host = (f.host + 1) % len(f.hosts)
				f.result = ""
			}
		case 1:
			f.editing = true
			f.paths.Focus()
		case 2:
			f.editing = true
			f.dir.Focus()
			f.dir.CursorEnd()
		}
	case key.Matches(msg, f.keys.Send):
		return f.send()
	case key.Matches(msg, f.keys.Receive):
		return f.receive()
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
	fields := strings.Fields(f.paths.Value())
	if len(fields) == 0 {
		f.result = "Enter at least one file path."
		return f, nil
	}
	paths := make([]string, 0, len(fields))
	for _, p := range fields {
		p = expandHome(p)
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
		target = styles.Value.Render(f.hosts[f.host]) + styles.Subtitle.Render("  (enter to change)")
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
		b.WriteString(styles.Subtitle.Render("s sends the files above; g moves inbox files into the receive folder."))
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

func (f filesTab) resize(width, _ int) tab {
	f.paths.Width = max(width-16, 8) // 16: marker, label, and cursor
	f.dir.Width = f.paths.Width
	return f
}
