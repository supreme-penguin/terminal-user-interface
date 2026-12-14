package ui

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"terminal-user-interface/internal/tailscale"
)

type driveMsg struct {
	text string
	err  error
}

// driveTab shares folders with the tailnet (Taildrive). Access is controlled
// by the tailnet's ACLs, so a permission error here usually means the node
// lacks the drive:share attribute.
type driveTab struct {
	client *tailscale.Client
	keys   keyMap

	loaded   bool
	fetching bool
	list     string
	err      error
	result   string

	listing scrollArea        // errors, or output that could not be read as a list
	shares  []tailscale.Share // what the list shows, when it could be read
	menu    listMenu

	width, height int

	name    textinput.Model
	path    textinput.Model
	focus   focusGroup // driveShares, driveName, or drivePath
	browser *picker    // non-nil while choosing the folder
	typing  bool       // a field has focus and takes typed keys
}

// Controls of the Drive tab, from top to bottom.
const (
	driveShares = iota
	driveName
	drivePath
)

func newDrive(client *tailscale.Client, keys keyMap) driveTab {
	name := newInput()
	name.Placeholder = "docs"
	name.CharLimit = 64
	name.Width = 20

	path := newInput()
	path.Placeholder = "/home/you/Documents"
	path.CharLimit = 0
	path.Width = 40
	focus := newFocusGroup(3, driveName)
	focus.setDisabled(driveShares, true) // until there is something to select
	return driveTab{client: client, keys: keys, name: name, path: path, focus: focus}
}

func (d driveTab) title() string { return "Drive" }

func (d driveTab) help() []key.Binding {
	return []key.Binding{d.keys.Edit, d.keys.Share, d.keys.Browse, d.keys.Unshare, d.keys.Reload, d.keys.Move}
}

func (d driveTab) capturing() bool { return d.typing || d.browser != nil }

func (d driveTab) typingHelp() []key.Binding {
	if d.browser != nil {
		return d.browser.help(d.keys)
	}
	return nil
}

func (d driveTab) update(msg tea.Msg) (tab, tea.Cmd) {
	switch msg := msg.(type) {
	case statusMsg:
		if !d.loaded && !d.fetching {
			d.fetching = true
			return d, d.fetch()
		}
		return d, nil

	case refreshMsg:
		if d.fetching {
			return d, nil
		}
		d.fetching = true
		return d, d.fetch()

	case driveMsg:
		d.fetching = false
		d.loaded = true
		d.err = msg.err
		if msg.err == nil {
			d.list = msg.text
		}
		d.setShares()
		switch {
		case d.err != nil:
			d.listing.setText(errorText(d.err))
		case d.list == "":
			d.listing.setText(styles.Subtitle.Render("No folders are shared from this machine."))
		default:
			d.listing.setText(d.list)
		}
		return d, nil

	case driveOpMsg:
		if msg.err != nil {
			d.result = msg.op + " failed: " + describe(msg.err)
			return d, notifyError(d.result)
		}
		d.result = ""
		return d, tea.Batch(notify(msg.done), d.fetch())

	case tea.MouseMsg:
		if len(d.shares) > 0 {
			d.menu.move(wheel(msg), len(d.shares))
		} else {
			d.listing.update(msg, d.keys)
		}
		return d, nil

	case tea.KeyMsg:
		if d.browser != nil {
			var paths []string
			d.browser, paths = d.browser.handleKey(msg)
			if len(paths) > 0 {
				d.path.SetValue(paths[0])
				d.result = ""
			}
			return d, nil
		}
		if d.typing {
			return d.onTypingKey(msg)
		}
		return d.onKey(msg)
	}
	return d, nil
}

// setShares reads the share list. Without any shares, the list cannot have focus.
func (d *driveTab) setShares() {
	d.shares = nil
	if d.err == nil {
		d.shares = tailscale.ParseShares(d.list)
	}
	d.menu.move(0, len(d.shares)) // keep the cursor inside a shorter list
	d.focus.setDisabled(driveShares, len(d.shares) == 0)
}

// move steps through the shares first, then on to the next control.
func (d *driveTab) move(by int) {
	if d.focus.is(driveShares) && d.menu.move(by, len(d.shares)) {
		return
	}
	d.focus.move(by)
}

// driveOpMsg is the outcome of a share or unshare.
type driveOpMsg struct {
	op   string
	err  error
	done string
}

func (d driveTab) fetch() tea.Cmd {
	client := d.client
	return func() tea.Msg {
		text, err := client.DriveList(context.Background())
		return driveMsg{text: text, err: err}
	}
}

func (d driveTab) onKey(msg tea.KeyMsg) (tab, tea.Cmd) {
	switch {
	case key.Matches(msg, d.keys.Up):
		d.move(-1)
	case key.Matches(msg, d.keys.Down):
		d.move(1)
	case key.Matches(msg, d.keys.Edit):
		if d.focus.is(driveShares) { // copy the share into the fields
			share := d.shares[d.menu.cursor]
			d.name.SetValue(share.Name)
			d.path.SetValue(share.Path)
			return d, nil
		}
		d.typing = true
		if d.focus.is(driveName) {
			d.name.Focus()
		} else {
			d.path.Focus()
			d.path.CursorEnd()
		}
	case key.Matches(msg, d.keys.Browse):
		start := expandHome(strings.TrimSpace(d.path.Value()))
		if start == "" {
			start, _ = os.UserHomeDir()
		}
		d.focus.set(drivePath)
		d.browser = newPicker(start, true)
	case key.Matches(msg, d.keys.Reload):
		return d, d.fetch()
	case key.Matches(msg, d.keys.Share):
		return d.confirmShare()
	case key.Matches(msg, d.keys.Unshare):
		return d.confirmUnshare()
	default:
		d.listing.update(msg, d.keys)
	}
	return d, nil
}

func (d driveTab) onTypingKey(msg tea.KeyMsg) (tab, tea.Cmd) {
	if msg.Type == tea.KeyEnter || msg.Type == tea.KeyEsc {
		d.typing = false
		d.name.Blur()
		d.path.Blur()
		return d, nil
	}
	d.result = "" // it described the old input
	var cmd tea.Cmd
	if d.focus.is(driveName) {
		d.name, cmd = d.name.Update(msg)
	} else {
		d.path, cmd = d.path.Update(msg)
	}
	return d, cmd
}

func (d driveTab) confirmShare() (tab, tea.Cmd) {
	name := strings.TrimSpace(d.name.Value())
	dir := expandHome(strings.TrimSpace(d.path.Value()))
	if !tailscale.ValidShareName(name) {
		d.result = "Share names use letters, spaces, _ and ( ) only."
		return d, nil
	}
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		d.result = fmt.Sprintf("%s is not a folder.", dir)
		return d, nil
	}
	client := d.client
	return d, openModal(&modal{
		title: fmt.Sprintf("Share %s as %q?", dir, strings.ToLower(name)),
		lines: []string{"Tailnet members allowed by your ACLs can read it as your user."},
		onYes: func() tea.Cmd {
			return func() tea.Msg {
				return driveOpMsg{op: "share", err: client.DriveShare(context.Background(), name, dir),
					done: "Shared " + dir + "."}
			}
		},
	})
}

// confirmUnshare asks before removing the selected share, or the one named in
// the form when the list does not have focus.
func (d driveTab) confirmUnshare() (tab, tea.Cmd) {
	name := strings.TrimSpace(d.name.Value())
	line := "Members will no longer see this share."
	if d.focus.is(driveShares) {
		share := d.shares[d.menu.cursor]
		name = share.Name
		line = "Members will no longer see " + share.Path + "."
	}
	if !tailscale.ValidShareName(name) {
		d.result = "Select a share, or type its name, to stop sharing it."
		return d, nil
	}
	client := d.client
	return d, openModal(&modal{
		title:  fmt.Sprintf("Stop sharing %q?", strings.ToLower(name)),
		lines:  []string{line},
		danger: true,
		onYes: func() tea.Cmd {
			return func() tea.Msg {
				return driveOpMsg{op: "unshare", err: client.DriveUnshare(context.Background(), name),
					done: "Stopped sharing " + name + "."}
			}
		},
	})
}

func (d driveTab) view(_ snapshot) string {
	if !d.loaded {
		return styles.Subtitle.Render("Loading shares…")
	}

	if d.browser != nil {
		return d.browser.view(d.width, d.height)
	}

	var b strings.Builder
	if len(d.shares) > 0 {
		b.WriteString(fit(d.sharesView(), d.width, d.height-shareFormRows))
	} else {
		b.WriteString(d.listing.view())
	}
	b.WriteString("\n\n")

	row := func(i int, label string, in textinput.Model) {
		b.WriteString(fieldRow(d.focus.is(i), label, 10, in.View()) + "\n")
	}
	row(driveName, "Name", d.name)
	row(drivePath, "Folder", d.path)

	b.WriteString("\n")
	if d.result != "" {
		b.WriteString(styles.Value.Render(d.result))
	} else {
		b.WriteString(styles.Subtitle.Render("b browses for a folder · s shares it · U stops sharing the selected share or the name above."))
	}
	return strings.TrimRight(b.String(), "\n")
}

func (d driveTab) sharesView() string {
	width := 0
	for _, s := range d.shares {
		width = max(width, len(s.Name))
	}
	items := make([]listItem, len(d.shares))
	for i, s := range d.shares {
		items[i].text = fmt.Sprintf("%-*s  %s", width, s.Name, s.Path)
	}
	return d.menu.view(items, d.width, d.height-shareFormRows, d.focus.is(driveShares))
}

func (d driveTab) resize(width, height int) tab {
	d.width, d.height = width, height
	d.listing.setSize(width, height-shareFormRows)
	d.path.Width = max(min(width-14, 60), 8)
	return d
}
