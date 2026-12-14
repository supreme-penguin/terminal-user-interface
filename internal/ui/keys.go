package ui

import "github.com/charmbracelet/bubbles/key"

// keyMap holds every keybinding. It implements help.KeyMap so the footer
// help bar and the expanded help view are generated from one source of truth.
type keyMap struct {
	// Global keys, handled by the root model.
	NextTab key.Binding
	PrevTab key.Binding
	// Plain-bracket alternates, used only when no text field has focus, for
	// terminals that do not send shift+tab.
	NextTabAlt key.Binding
	PrevTabAlt key.Binding
	Refresh    key.Binding
	Help       key.Binding
	Palette    key.Binding // search every action; ":" only outside text fields
	Quit       key.Binding

	// Tab-specific keys, handled by the tab that shows them in its help.
	Ping     key.Binding // peers: ping the selected peer
	Netcheck key.Binding // diagnostics: run netcheck
	DNS      key.Binding // diagnostics: show DNS status

	// Number keys jump straight to a tab: 1 is the first, 0 the tenth.
	TabNumber key.Binding

	// List navigation, shared by list-style tabs.
	Up   key.Binding
	Down key.Binding

	// Scrolling, shared by panes with long text.
	PageUp   key.Binding
	PageDown key.Binding
	Top      key.Binding
	Bottom   key.Binding

	// Footer entries only: each stands for a pair of the bindings above, to
	// save room. They are never matched against a key press.
	Tabs   key.Binding
	Move   key.Binding
	Page   key.Binding
	Accept key.Binding
	Leave  key.Binding

	// Preferences tab.
	Edit       key.Binding // toggle, cycle, or edit the selected preference
	Apply      key.Binding // review and apply staged changes
	Discard    key.Binding // drop staged changes
	Connect    key.Binding // tailscale up
	Disconnect key.Binding // tailscale down (confirmed)
	Logout     key.Binding // tailscale logout (confirmed)

	// Peers tab: remote sessions.
	SSH key.Binding // open an SSH session to the selected peer
	NC  key.Binding // connect stdin/stdout to a port on the selected peer

	// Files tab.
	Send    key.Binding // send the listed files to the chosen peer
	Receive key.Binding // move inbox files into the receive folder

	Browse key.Binding // choose files or a folder from a list
	Prev   key.Binding // previous peer
	Next   key.Binding // next peer

	// File browser: footer entries only, its keys are fixed in picker.go.
	PickOpen  key.Binding
	PickMark  key.Binding
	PickUp    key.Binding
	PickClose key.Binding

	// Exit nodes tab.
	UseExit key.Binding // start or stop using the selected exit node

	// Accounts tab.
	Remove key.Binding // remove the selected account from this machine

	// Serve tab.
	Serve  key.Binding // share a local port on the tailnet
	Funnel key.Binding // share a local port on the public internet
	Cert   key.Binding // fetch a TLS certificate to files
	Reset  key.Binding // remove all serve configuration

	// Drive tab.
	Share   key.Binding // share a folder
	Unshare key.Binding // stop sharing a folder by name
	Reload  key.Binding // re-read the share list

	// Commands tab.
	Run    key.Binding // run the selected command
	Filter key.Binding // start typing a filter for the list
	Cancel key.Binding // stop the running command, or clear the filter

	Press key.Binding // dashboard: press the button

	// Confirmation modal.
	Yes key.Binding
	No  key.Binding
}

func newKeyMap() keyMap {
	return keyMap{
		NextTab:    key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next tab")),
		PrevTab:    key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("shift+tab", "prev tab")),
		NextTabAlt: key.NewBinding(key.WithKeys("]"), key.WithHelp("]", "next tab")),
		PrevTabAlt: key.NewBinding(key.WithKeys("["), key.WithHelp("[", "prev tab")),
		Refresh:    key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refresh")),
		Help:       key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		Palette:    key.NewBinding(key.WithKeys("ctrl+p", ":"), key.WithHelp("ctrl+p", "all actions")),
		Quit:       key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),

		Ping:     key.NewBinding(key.WithKeys("p"), key.WithHelp("p", "ping peer")),
		Netcheck: key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "netcheck")),
		DNS:      key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "dns status")),

		TabNumber: key.NewBinding(key.WithKeys("1", "2", "3", "4", "5", "6", "7", "8", "9", "0"), key.WithHelp("1-9, 0", "go to tab")),

		Up:   key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
		Down: key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),

		PageUp:   key.NewBinding(key.WithKeys("pgup"), key.WithHelp("pgup", "scroll up")),
		PageDown: key.NewBinding(key.WithKeys("pgdown"), key.WithHelp("pgdn", "scroll down")),
		Top:      key.NewBinding(key.WithKeys("home", "g"), key.WithHelp("home/g", "top")),
		Bottom:   key.NewBinding(key.WithKeys("end", "G"), key.WithHelp("end/G", "bottom")),

		Tabs:   key.NewBinding(key.WithKeys("tab", "shift+tab"), key.WithHelp("tab/shift+tab", "tabs")),
		Move:   key.NewBinding(key.WithKeys("up", "down"), key.WithHelp("↑/↓", "move")),
		Page:   key.NewBinding(key.WithKeys("pgup", "pgdown"), key.WithHelp("pgup/pgdn", "scroll")),
		Accept: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "accept")),
		Leave:  key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "stop typing")),

		Edit:       key.NewBinding(key.WithKeys("enter", " "), key.WithHelp("enter", "change")),
		Apply:      key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "apply changes")),
		Discard:    key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "discard")),
		Connect:    key.NewBinding(key.WithKeys("u"), key.WithHelp("u", "connect")),
		Disconnect: key.NewBinding(key.WithKeys("x"), key.WithHelp("x", "disconnect")),
		Logout:     key.NewBinding(key.WithKeys("L"), key.WithHelp("L", "log out")),

		SSH: key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "ssh")),
		NC:  key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "connect to port")),

		Send:    key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "send files")),
		Receive: key.NewBinding(key.WithKeys("g"), key.WithHelp("g", "receive files")),
		Browse:  key.NewBinding(key.WithKeys("b"), key.WithHelp("b", "browse")),
		Prev:    key.NewBinding(key.WithKeys("left", "h"), key.WithHelp("←/h", "previous peer")),
		Next:    key.NewBinding(key.WithKeys("right", "l"), key.WithHelp("→/l", "next peer")),

		PickOpen:  key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "open/choose")),
		PickMark:  key.NewBinding(key.WithKeys(" "), key.WithHelp("space", "mark file")),
		PickUp:    key.NewBinding(key.WithKeys("left"), key.WithHelp("←", "parent folder")),
		PickClose: key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "close")),

		UseExit: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "use/stop using")),

		Remove: key.NewBinding(key.WithKeys("R"), key.WithHelp("R", "remove account")),

		Serve:   key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "serve port")),
		Funnel:  key.NewBinding(key.WithKeys("f"), key.WithHelp("f", "funnel port")),
		Cert:    key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "get cert")),
		Reset:   key.NewBinding(key.WithKeys("X"), key.WithHelp("X", "reset serve")),
		Share:   key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "share folder")),
		Unshare: key.NewBinding(key.WithKeys("U"), key.WithHelp("U", "unshare")),
		Reload:  key.NewBinding(key.WithKeys("l"), key.WithHelp("l", "reload list")),

		Run:    key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "run")),
		Cancel: key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel/clear filter")),
		Filter: key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "filter")),

		Press: key.NewBinding(key.WithKeys("enter", " "), key.WithHelp("enter", "press button")),

		Yes: key.NewBinding(key.WithKeys("y"), key.WithHelp("y", "confirm")),
		No:  key.NewBinding(key.WithKeys("n", "esc"), key.WithHelp("n", "cancel")),
	}
}

// ShortHelp is the global part of the footer.
func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Tabs, k.Help, k.Palette, k.Refresh, k.Quit}
}

// FullHelp is the global part of the expanded "?" help.
func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.NextTab, k.PrevTab},
		{k.NextTabAlt, k.PrevTabAlt, k.TabNumber},
		{k.Palette, k.Refresh},
		{k.Help, k.Quit},
	}
}
