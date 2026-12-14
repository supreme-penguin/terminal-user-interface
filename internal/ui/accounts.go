package ui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"

	"terminal-user-interface/internal/tailscale"
)

type accountsMsg struct {
	accounts []tailscale.Account
	err      error
}

type accountOpMsg struct {
	op  string
	err error
}

// accountsTab lists logged-in accounts and can switch between them or remove
// one. Both actions are confirmed first. Switching is alpha in the CLI.
type accountsTab struct {
	client *tailscale.Client
	keys   keyMap

	table    table.Model
	accounts []tailscale.Account // same order as the table rows
	loaded   bool
	fetching bool
	err      error
	result   string
}

var accountColumns = []table.Column{
	{Title: "Account", Width: 24},
	{Title: "Tailnet", Width: 24},
	{Title: "Active", Width: 8},
}

func newAccounts(client *tailscale.Client, keys keyMap) accountsTab {
	return accountsTab{client: client, keys: keys, table: newTable(accountColumns, 8)}
}

func (a accountsTab) title() string { return "Accounts" }

func (a accountsTab) help() []key.Binding {
	return []key.Binding{a.keys.Move, a.keys.Edit, a.keys.Remove}
}

func (a accountsTab) capturing() bool { return false }

func (a accountsTab) update(msg tea.Msg) (tab, tea.Cmd) {
	switch msg := msg.(type) {
	case statusMsg:
		if !a.loaded && !a.fetching {
			a.fetching = true
			return a, a.fetch()
		}
		return a, nil

	case refreshMsg:
		if a.fetching {
			return a, nil
		}
		a.fetching = true
		return a, a.fetch()

	case accountsMsg:
		a.fetching = false
		a.loaded = true
		a.err = msg.err
		if msg.err == nil {
			a.setAccounts(msg.accounts)
		}
		return a, nil

	case accountOpMsg:
		if msg.err != nil {
			a.result = msg.op + " failed: " + describe(msg.err)
			return a, notifyError(a.result)
		}
		a.result = ""
		done := "Switched account."
		if msg.op == "remove" {
			done = "Removed the account from this machine."
		}
		return a, tea.Batch(notify(done), refreshAll) // another account has its own preferences and shares

	case tea.MouseMsg:
		scrollTable(&a.table, msg)
		return a, nil

	case tea.KeyMsg:
		return a.onKey(msg)
	}
	return a, nil
}

func (a *accountsTab) setAccounts(accts []tailscale.Account) {
	a.accounts = accts
	rows := make([]table.Row, 0, len(accts))
	for _, acc := range accts {
		name := acc.Account
		if acc.Nickname != "" {
			name = acc.Nickname
		}
		active := ""
		if acc.Selected {
			active = "yes"
		}
		rows = append(rows, table.Row{name, acc.Tailnet, active})
	}
	setTableRows(&a.table, rows)
}

func (a accountsTab) fetch() tea.Cmd {
	client := a.client
	return func() tea.Msg {
		accts, err := client.Accounts(context.Background())
		return accountsMsg{accounts: accts, err: err}
	}
}

func (a accountsTab) selected() (tailscale.Account, bool) {
	i := a.table.Cursor()
	if i < 0 || i >= len(a.accounts) {
		return tailscale.Account{}, false
	}
	return a.accounts[i], true
}

func (a accountsTab) onKey(msg tea.KeyMsg) (tab, tea.Cmd) {
	acc, ok := a.selected()
	switch {
	case key.Matches(msg, a.keys.Edit):
		if !ok || acc.Selected {
			return a, nil
		}
		client, id := a.client, acc.ID
		return a, openModal(&modal{
			title: "Switch account?",
			lines: []string{
				"Switch this machine to " + accountName(acc) + ".",
				"Switching is an alpha feature of the Tailscale CLI. Open connections will drop.",
			},
			onYes: func() tea.Cmd {
				return func() tea.Msg {
					return accountOpMsg{op: "switch", err: client.SwitchAccount(context.Background(), id)}
				}
			},
		})
	case key.Matches(msg, a.keys.Remove):
		if !ok {
			return a, nil
		}
		client, id := a.client, acc.ID
		return a, openModal(&modal{
			title: "Remove account from this machine?",
			lines: []string{
				fmt.Sprintf("%s will no longer be available for switching here.", accountName(acc)),
				"The account itself is not deleted; log in again to add it back.",
			},
			danger: true,
			onYes: func() tea.Cmd {
				return func() tea.Msg {
					return accountOpMsg{op: "remove", err: client.RemoveAccount(context.Background(), id)}
				}
			},
		})
	}
	var cmd tea.Cmd
	a.table, cmd = a.table.Update(msg)
	return a, cmd
}

func accountName(acc tailscale.Account) string {
	if acc.Nickname != "" {
		return acc.Nickname
	}
	return acc.Account
}

func (a accountsTab) view(_ snapshot) string {
	if !a.loaded {
		return styles.Subtitle.Render("Loading accounts…")
	}
	if a.err != nil {
		return strings.Join([]string{
			errorText(a.err),
			"",
			styles.Subtitle.Render("Account switching is alpha in the Tailscale CLI and may be unavailable."),
		}, "\n")
	}
	if len(a.accounts) == 0 {
		return styles.Subtitle.Render("No accounts found.")
	}
	var b strings.Builder
	b.WriteString(a.table.View())
	b.WriteString("\n\n")
	if a.result != "" {
		b.WriteString(styles.Value.Render(a.result))
	} else {
		b.WriteString(styles.Subtitle.Render("enter switches to the selected account; R removes it from this machine."))
	}
	return b.String()
}

func (a accountsTab) resize(width, height int) tab {
	resizeTable(&a.table, accountColumns, width, height-3, 48) // a blank line and up to two lines of text
	return a
}
