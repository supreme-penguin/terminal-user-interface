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
// in use. The selected one can be started or stopped here.
type exitNodesTab struct {
	client *tailscale.Client
	keys   keyMap
	table  table.Model
	nodes  []tailscale.Peer // same order as the table rows
}

var exitNodeColumns = []table.Column{
	{Title: "Exit node", Width: 22},
	{Title: "Address", Width: 16},
	{Title: "State", Width: 9},
	{Title: "In use", Width: 8},
}

func newExitNodes(client *tailscale.Client, keys keyMap) exitNodesTab {
	return exitNodesTab{client: client, keys: keys, table: newTable(exitNodeColumns, 10)}
}

func (e exitNodesTab) title() string { return "Exit nodes" }

func (e exitNodesTab) help() []key.Binding {
	return []key.Binding{e.keys.UseExit, e.keys.Move}
}

func (e exitNodesTab) update(msg tea.Msg) (tab, tea.Cmd) {
	if s, ok := msg.(statusMsg); ok && s.err == nil {
		e.setNodes(s.status)
		return e, nil
	}
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if key.Matches(msg, e.keys.UseExit) {
			return e, e.confirmUse()
		}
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

	e.nodes = nodes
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

// confirmUse asks before sending this machine's traffic through the selected
// node, or before stopping if it is already in use.
func (e exitNodesTab) confirmUse() tea.Cmd {
	i := e.table.Cursor()
	if i < 0 || i >= len(e.nodes) {
		return nil
	}
	n := e.nodes[i]
	m := &modal{
		title: "Use " + n.HostName + " as exit node?",
		lines: []string{"All internet traffic from this machine will go through it."},
	}
	value := firstIP(n.TailscaleIPs)
	switch {
	case n.ExitNode:
		m.title = "Stop using " + n.HostName + " as exit node?"
		m.lines = []string{"Internet traffic will leave from this machine directly again."}
		value = ""
	case !n.Online:
		m.danger = true
		m.lines = append(m.lines, "It is offline, so this machine will lose internet access until it is back.")
	}
	m.onYes = func() tea.Cmd {
		return applyChanges(e.client, []tailscale.Change{{Flag: "exit-node", Value: value}}, "")
	}
	return openModal(m)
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
		styles.Subtitle.Render("enter starts or stops using the selected machine for all internet traffic."),
	}, "\n")
}

// capturing is false: this tab takes no typed text.
func (e exitNodesTab) capturing() bool { return false }

func (e exitNodesTab) resize(width, height int) tab {
	resizeTable(&e.table, exitNodeColumns, width, height-3, 40) // a blank line and up to two lines of text
	return e
}
