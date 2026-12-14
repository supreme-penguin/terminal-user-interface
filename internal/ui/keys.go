package ui

import "github.com/charmbracelet/bubbles/key"

// keyMap holds every keybinding. It implements help.KeyMap so the footer
// help bar and the expanded help view are generated from one source of truth.
type keyMap struct {
	// Global keys, handled by the root model.
	NextTab key.Binding
	PrevTab key.Binding
	Refresh key.Binding
	Help    key.Binding
	Quit    key.Binding

	// Tab-specific keys, handled by the tab that shows them in its help.
	Ping     key.Binding // peers: ping the selected peer
	Netcheck key.Binding // diagnostics: run netcheck
	DNS      key.Binding // diagnostics: show DNS status
}

func newKeyMap() keyMap {
	return keyMap{
		NextTab: key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next tab")),
		PrevTab: key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("shift+tab", "prev tab")),
		Refresh: key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refresh")),
		Help:    key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "more help")),
		Quit:    key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),

		Ping:     key.NewBinding(key.WithKeys("p"), key.WithHelp("p", "ping peer")),
		Netcheck: key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "netcheck")),
		DNS:      key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "dns status")),
	}
}

// ShortHelp is the global part of the footer.
func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.NextTab, k.Refresh, k.Help, k.Quit}
}

// FullHelp is the global part of the expanded "?" help.
func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.NextTab, k.PrevTab},
		{k.Refresh},
		{k.Help, k.Quit},
	}
}
