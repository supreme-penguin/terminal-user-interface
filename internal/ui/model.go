// Package ui contains the Bubble Tea model, views and styling for the app.
package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type screen int

const (
	screenMenu screen = iota
	screenAbout
)

type menuItem struct {
	title string
	desc  string
}

var menuItems = []menuItem{
	{"Hello", "Show a friendly greeting"},
	{"Settings", "Placeholder for your preferences"},
	{"About", "What this app is and how it's built"},
	{"Quit", "Exit the application"},
}

// Model is the root Bubble Tea model.
type Model struct {
	width, height int
	screen        screen
	cursor        int
	status        string
	keys          keyMap
	help          help.Model
	showFullHelp  bool
}

// New returns the initial model.
func New() Model {
	return Model{
		screen: screenMenu,
		keys:   newKeyMap(),
		help:   help.New(),
	}
}

// Init is called once when the program starts.
func (m Model) Init() tea.Cmd { return nil }

// Update handles messages and returns the next model state.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.help.Width = msg.Width
		return m, nil

	case tea.KeyMsg:
		m.status = ""
		return m.handleKey(msg)
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// ctrl+c always quits; "q" quits only from the menu so it can't
	// accidentally exit while reading a sub-screen.
	if msg.String() == "ctrl+c" || (m.screen == screenMenu && key.Matches(msg, m.keys.Quit)) {
		return m, tea.Quit
	}

	if key.Matches(msg, m.keys.Help) {
		m.showFullHelp = !m.showFullHelp
		return m, nil
	}

	switch m.screen {
	case screenMenu:
		return m.handleMenuKey(msg)
	case screenAbout:
		if key.Matches(msg, m.keys.Back, m.keys.Select) {
			m.screen = screenMenu
		}
	}
	return m, nil
}

func (m Model) handleMenuKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Up):
		if m.cursor > 0 {
			m.cursor--
		}
	case key.Matches(msg, m.keys.Down):
		if m.cursor < len(menuItems)-1 {
			m.cursor++
		}
	case key.Matches(msg, m.keys.Select):
		switch menuItems[m.cursor].title {
		case "Hello":
			m.status = "Hello from the terminal! 👋"
		case "Settings":
			m.status = "Settings aren't wired up yet."
		case "About":
			m.screen = screenAbout
		case "Quit":
			return m, tea.Quit
		}
	}
	return m, nil
}

// View renders the current screen.
func (m Model) View() string {
	if m.width == 0 {
		return "loading…"
	}

	var body string
	switch m.screen {
	case screenAbout:
		body = m.aboutView()
	default:
		body = m.menuView()
	}

	header := styles.Title.Render("Terminal User Interface")
	footer := m.footerView()

	content := lipgloss.JoinVertical(lipgloss.Left,
		header,
		"",
		styles.Box.Render(body),
		"",
		footer,
	)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
}

func (m Model) menuView() string {
	var b strings.Builder
	for i, item := range menuItems {
		if i == m.cursor {
			b.WriteString(styles.Selected.Render("› " + item.title))
		} else {
			b.WriteString(styles.Item.Render(item.title))
		}
		b.WriteString("\n")
		if i == m.cursor {
			b.WriteString(styles.Desc.Render(item.desc))
			b.WriteString("\n")
		}
	}
	if m.status != "" {
		b.WriteString("\n")
		b.WriteString(styles.Status.Render(m.status))
	}
	return b.String()
}

func (m Model) aboutView() string {
	return styles.Body.Render(strings.Join([]string{
		"A starter TUI built with the Charm stack:",
		"",
		"  • Bubble Tea  – the Elm-style event loop",
		"  • Bubbles     – reusable components (help, keys)",
		"  • Lip Gloss   – layout and styling",
		"  • Log         – structured logs written to a file",
		"",
		styles.Subtitle.Render("press esc to go back"),
	}, "\n"))
}

func (m Model) footerView() string {
	m.help.ShowAll = m.showFullHelp
	return m.help.View(m.keys)
}
