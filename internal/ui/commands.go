package ui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"terminal-user-interface/internal/tailscale"
)

type cmdResultMsg struct {
	name string
	out  tailscale.Output
	err  error
}

// commandsTab is a command palette over the fixed read-only command list. It
// cannot run anything that changes state; see tailscale.ReadOnlyCommands.
type commandsTab struct {
	client *tailscale.Client
	keys   keyMap

	filter    textinput.Model
	filtering bool
	cursor    int

	argFor *tailscale.Command // command waiting for its one argument
	argCmd tailscale.Command  // last command that asked for an argument
	arg    textinput.Model

	busy    bool
	spin    spinner.Model
	pending string // name of the command running now
	ran     string // name of the last command run
	out     tailscale.Output
	err     error
	done    bool // a command has finished at least once
}

func newCommands(client *tailscale.Client, keys keyMap) commandsTab {
	f := newInput()
	f.Placeholder = "type to filter"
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
	return []key.Binding{c.keys.Up, c.keys.Down, c.keys.Run, c.keys.Filter, c.keys.Clear}
}

func (c commandsTab) capturing() bool { return c.filtering || c.argFor != nil }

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
	case key.Matches(msg, c.keys.Down):
		if c.cursor < len(list)-1 {
			c.cursor++
		}
	case key.Matches(msg, c.keys.Filter):
		c.filtering = true
		c.filter.Focus()
	case key.Matches(msg, c.keys.Clear):
		c.filter.SetValue("")
		c.cursor = 0
	case key.Matches(msg, c.keys.Run):
		if c.busy || c.cursor >= len(list) {
			return c, nil
		}
		if list[c.cursor].ArgHint != "" {
			cmd := list[c.cursor]
			c.argFor = &cmd
			c.arg.Placeholder = cmd.ArgHint
			c.arg.SetValue("")
			c.arg.Focus()
			return c, nil
		}
		return c.run(list[c.cursor])
	}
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
		cmd, ok := tailscale.ArgCommand(*c.argFor, c.arg.Value())
		c.argCmd = *c.argFor
		c.argFor = nil
		c.arg.Blur()
		if !ok {
			c.err = fmt.Errorf("enter a valid %s", strings.ToLower(c.argCmd.ArgHint))
			c.done = false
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
	c.busy = true
	c.pending = cmd.Name
	return c, tea.Batch(c.spin.Tick, func() tea.Msg {
		out, err := client.RunReadOnly(context.Background(), cmd)
		return cmdResultMsg{name: cmd.Name, out: out, err: err}
	})
}

func (c commandsTab) view(_ int, _ snapshot) string {
	var b strings.Builder

	b.WriteString(styles.Label.Render("Filter  "))
	b.WriteString(c.filter.View())
	b.WriteString("\n")
	if c.argFor != nil {
		b.WriteString(styles.Label.Render(fmt.Sprintf("%-8s", c.argFor.ArgHint)))
		b.WriteString(c.arg.View())
		b.WriteString(styles.Subtitle.Render("  enter runs, esc cancels"))
	}
	b.WriteString("\n\n")

	list := c.visible()
	if len(list) == 0 {
		b.WriteString(styles.Subtitle.Render("No commands match."))
		b.WriteString("\n")
	}
	for i, cmd := range list {
		marker := "  "
		name := styles.Value.Render(fmt.Sprintf("%-19s", cmd.Name))
		if i == c.cursor {
			marker = styles.Selected.Render("› ")
			name = styles.Selected.Render(fmt.Sprintf("%-19s", cmd.Name))
		}
		b.WriteString(marker + name + styles.Subtitle.Render(cmd.Desc) + "\n")
	}

	b.WriteString("\n")
	switch {
	case c.busy:
		b.WriteString(c.spin.View() + " running " + c.pending + "…")
	case c.err != nil:
		b.WriteString(errorText(c.err))
	case c.done:
		b.WriteString(styles.Label.Render("output of " + c.ran))
		if c.out.ExitCode != 0 {
			b.WriteString(styles.Warn.Render(fmt.Sprintf("  (exit status %d)", c.out.ExitCode)))
		}
		b.WriteString("\n")
		text := c.out.Text
		if text == "" {
			text = "(no output)"
		}
		b.WriteString(styles.Value.Render(truncateLines(text, 12)))
	default:
		b.WriteString(styles.Subtitle.Render("enter runs the selected command. Only read-only commands are listed."))
	}
	return strings.TrimRight(b.String(), "\n")
}
