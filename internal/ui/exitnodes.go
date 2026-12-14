package ui

import (
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"

	"terminal-user-interface/internal/tailscale"
)

// exitNodesTab lists the peers that offer to be exit nodes and marks the one
// in use. Choosing one is done in the Preferences tab.
type exitNodesTab struct {
	table table.Model
}

var exitNodeColumns = []table.Column{
	{Title: "Exit node", Width: 22},
	{Title: "Address", Width: 16},
	{Title: "State", Width: 9},
	{Title: "In use", Width: 8},
}

func newExitNodes() exitNodesTab {
	return exitNodesTab{table: newTable(exitNodeColumns, 10)}
}

func (e exitNodesTab) title() string { return "Exit nodes" }

func (e exitNodesTab) help() []key.Binding { return nil }

func (e exitNodesTab) update(msg tea.Msg) (tab, tea.Cmd) {
	if s, ok := msg.(statusMsg); ok && s.err == nil {
		e.setNodes(s.status)
		return e, nil
	}
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		e.table, cmd = e.table.Update(msg)
	case tea.MouseMsg:
		scrollTable(&e.table, msg)
	}
	return e, cmd
}

func (e *exitNodesTab) setNodes(s tailscale.Status) {
	var nodes []tailscale.Peer
	for _, p := range s.Peer {
		if p.ExitNodeOption {
			nodes = append(nodes, p)
		}
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].HostName < nodes[j].HostName })

	rows := make([]table.Row, 0, len(nodes))
	for _, n := range nodes {
		inUse := ""
		if n.ExitNode {
			inUse = "yes"
		}
		rows = append(rows, table.Row{n.HostName, firstIP(n.TailscaleIPs), onlineText(n), inUse})
	}
	setTableRows(&e.table, rows)
}

func (e exitNodesTab) view(snap snapshot) string {
	if !snap.loaded {
		return styles.Subtitle.Render("Loading exit nodes…")
	}
	if snap.err != nil && len(e.table.Rows()) == 0 {
		return errorText(snap.err)
	}
	if len(e.table.Rows()) == 0 {
		return styles.Subtitle.Render("No machines on your tailnet are offering to be exit nodes.")
	}
	return strings.Join([]string{
		e.table.View(),
		"",
		styles.Subtitle.Render("Offered by machines on your tailnet. To use one, set Exit node in Preferences."),
	}, "\n")
}

// capturing is false: this tab takes no typed text.
func (e exitNodesTab) capturing() bool { return false }

func (e exitNodesTab) resize(width, height int) tab {
	resizeTable(&e.table, exitNodeColumns, width, height-3, 40) // a blank line and up to two lines of text
	return e
}
