package ui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"terminal-user-interface/internal/tailscale"
)

const (
	commandListWidth = 21 // marker plus the longest command name
	commandHeadRows  = 2  // filter row and a blank row above the panes
	outputHeadRows   = 4  // description, prompt, and output title above the output
)

type cmdResultMsg struct {
	name string
	out  tailscale.Output
	err  error
}

// commandsTab runs commands from the fixed read-only list and shows their
// output beside it. It cannot run anything that changes state; see
// tailscale.ReadOnlyCommands.
type commandsTab struct {
	client *tailscale.Client
	keys   keyMap

	width, height int

	filter    textinput.Model
	filtering bool
	cursor    int

	argFor *tailscale.Command // command waiting for its one argument
	arg    textinput.Model
	argErr string

	busy      bool
	cancel    context.CancelFunc // stops the running command
	cancelled bool
	spin      spinner.Model
	pending   string // name of the command running now
	ran       string // name of the last command run
	out       tailscale.Output
	output    scrollArea
	err       error
	done      bool // a command has finished at least once
}

func newCommands(client *tailscale.Client, keys keyMap) commandsTab {
	f := newInput()
	f.Placeholder = "press / to filter"
	f.CharLimit = 40
	f.Width = 24
	return commandsTab{
		client: client,
		keys:   keys,
		filter: f,
		arg:    newInput(),
		spin:   spinner.New(spinner.WithSpinner(spinner.Dot)),
	}
}

func (c commandsTab) title() string { return "Commands" }

func (c commandsTab) help() []key.Binding {
	return []key.Binding{c.keys.Run, c.keys.Filter, c.keys.Page, c.keys.Cancel, c.keys.Move}
}

func (c commandsTab) capturing() bool { return c.filtering || c.argFor != nil }

func (c commandsTab) panes() split {
	return newSplit(c.width, c.height-commandHeadRows, commandListWidth, 34)
}

func (c commandsTab) resize(width, height int) tab {
	c.width, c.height = width, height
	p := c.panes()
	c.output.setSize(p.rightW, p.rightH-outputHeadRows)
	c.arg.Width = max(p.rightW-14, 8)
	return c
}

// visible returns the commands matching the filter text.
func (c commandsTab) visible() []tailscale.Command {
	q := strings.ToLower(strings.TrimSpace(c.filter.Value()))
	var out []tailscale.Command
	for _, cmd := range tailscale.ReadOnlyCommands {
		if q == "" || strings.Contains(strings.ToLower(cmd.Name+" "+cmd.Desc), q) {
			out = append(out, cmd)
		}
	}
	return out
}

func (c commandsTab) update(msg tea.Msg) (tab, tea.Cmd) {
	switch msg := msg.(type) {
	case spinner.TickMsg:
		if !c.busy {
			return c, nil
		}
		var cmd tea.Cmd
		c.spin, cmd = c.spin.Update(msg)
		return c, cmd

	case cmdResultMsg:
		c.busy = false
		c.done = true
		c.ran = msg.name
		c.out = msg.out
		c.err = msg.err
		text := c.out.Text
		if text == "" {
			text = "(no output)"
		}
		c.output.setText(text)
		c.output.top()
		return c, nil

	case runCommandMsg: // from the action palette
		if c.busy || c.capturing() {
			return c, nil
		}
		c.filter.SetValue("")
		for i, cmd := range c.visible() {
			if cmd.Name == msg.name {
				c.cursor = i
			}
		}
		return c.start()

	case tea.MouseMsg:
		c.output.update(msg, c.keys)
		return c, nil

	case tea.KeyMsg:
		if c.argFor != nil {
			return c.onArgKey(msg)
		}
		if c.filtering {
			return c.onFilterKey(msg)
		}
		return c.onKey(msg)
	}
	return c, nil
}

func (c commandsTab) onKey(msg tea.KeyMsg) (tab, tea.Cmd) {
	list := c.visible()
	switch {
	case key.Matches(msg, c.keys.Up):
		if c.cursor > 0 {
			c.cursor--
		}
		c.argErr = ""
	case key.Matches(msg, c.keys.Down):
		if c.cursor < len(list)-1 {
			c.cursor++
		}
		c.argErr = ""
	case key.Matches(msg, c.keys.Filter):
		c.filtering = true
		c.filter.Focus()
	case key.Matches(msg, c.keys.Cancel):
		// esc stops a running command first, then clears the filter.
		if c.busy {
			c.cancelled = true
			c.cancel()
			return c, nil
		}
		c.filter.SetValue("")
		c.cursor = 0
	case key.Matches(msg, c.keys.Run):
		return c.start()
	default:
		c.output.update(msg, c.keys)
	}
	return c, nil
}

// start runs the selected command, asking for its argument first if it has one.
func (c commandsTab) start() (tab, tea.Cmd) {
	list := c.visible()
	if c.busy || c.cursor >= len(list) {
		return c, nil
	}
	c.argErr = ""
	cmd := list[c.cursor]
	if cmd.ArgHint == "" {
		return c.run(cmd)
	}
	c.argFor = &cmd
	c.arg.Placeholder = cmd.ArgHint
	c.arg.SetValue("")
	c.arg.Focus()
	return c, nil
}

// onArgKey takes the one value a command needs. enter runs it, esc cancels.
func (c commandsTab) onArgKey(msg tea.KeyMsg) (tab, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEsc:
		c.argFor = nil
		c.arg.Blur()
		return c, nil
	case tea.KeyEnter:
		hint := c.argFor.ArgHint
		cmd, ok := tailscale.ArgCommand(*c.argFor, c.arg.Value())
		c.argFor = nil
		c.arg.Blur()
		if !ok {
			c.argErr = "Enter a valid " + hint + "."
			return c, nil
		}
		return c.run(cmd)
	}
	var cmd tea.Cmd
	c.arg, cmd = c.arg.Update(msg)
	return c, cmd
}

// onFilterKey edits the filter. enter and esc both stop typing and keep the
// text; a second esc clears it.
func (c commandsTab) onFilterKey(msg tea.KeyMsg) (tab, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEnter, tea.KeyEsc:
		c.filtering = false
		c.filter.Blur()
		return c, nil
	}
	var cmd tea.Cmd
	c.filter, cmd = c.filter.Update(msg)
	c.cursor = 0
	return c, cmd
}

func (c commandsTab) run(cmd tailscale.Command) (tab, tea.Cmd) {
	client := c.client
	ctx, cancel := context.WithCancel(context.Background())
	c.busy, c.cancelled = true, false
	c.cancel = cancel
	c.pending = cmd.Name
	return c, tea.Batch(c.spin.Tick, func() tea.Msg {
		defer cancel()
		out, err := client.RunReadOnly(ctx, cmd)
		return cmdResultMsg{name: cmd.Name, out: out, err: err}
	})
}

func (c commandsTab) view(_ snapshot) string {
	p := c.panes()
	head := styles.Label.Render("Filter  ") + c.filter.View()
	return fit(head, c.width, commandHeadRows) + "\n" + p.render(c.listView(p.leftH), c.outputView(p.rightW))
}

func (c commandsTab) listView(height int) string {
	list := c.visible()
	if len(list) == 0 {
		return styles.Subtitle.Render("No commands match.")
	}
	var lines []string
	start, end := window(c.cursor, len(list), height)
	for i := start; i < end; i++ {
		if i == c.cursor {
			lines = append(lines, styles.Selected.Render("› "+list[i].Name))
		} else {
			lines = append(lines, "  "+styles.Value.Render(list[i].Name))
		}
	}
	return strings.Join(lines, "\n")
}

// outputView is the second pane: what the selected command does, its
// argument prompt, and the output of the last run.
func (c commandsTab) outputView(width int) string {
	desc := ""
	if list := c.visible(); c.cursor < len(list) {
		desc = list[c.cursor].Desc
	}
	prompt := ""
	switch {
	case c.argFor != nil:
		prompt = styles.Label.Render(c.argFor.ArgHint+"  ") + c.arg.View()
	case c.argErr != "":
		prompt = styles.Warn.Render(c.argErr)
	}

	title, body := "", ""
	switch {
	case c.busy:
		title = c.spin.View() + " running " + c.pending + "…  " + styles.Subtitle.Render("esc cancels")
	case c.cancelled:
		title = styles.Subtitle.Render(c.ran + " was cancelled.")
	case c.err != nil:
		title = styles.Label.Render(c.ran)
		body = errorText(c.err)
	case c.done:
		title = styles.Label.Render("output of " + c.ran)
		if c.out.ExitCode != 0 {
			title += styles.Warn.Render(fmt.Sprintf("  (exit status %d)", c.out.ExitCode))
		}
		body = c.output.view()
	default:
		title = styles.Subtitle.Render("enter runs it. All of these only read.")
	}
	head := []string{styles.Value.Render(desc), prompt, "", title}
	for i := range head {
		head[i] = ansi.Truncate(head[i], width, "…")
	}
	return strings.Join(append(head, body), "\n")
}
