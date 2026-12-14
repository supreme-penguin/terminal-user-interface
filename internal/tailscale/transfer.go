package tailscale

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Account is one logged-in Tailscale account, from `tailscale switch --list --json`.
type Account struct {
	ID       string `json:"id"`
	Nickname string `json:"nickname"`
	Tailnet  string `json:"tailnet"`
	Account  string `json:"account"`
	Selected bool   `json:"selected"`
}

// ParseAccounts decodes `tailscale switch --list --json` output.
func ParseAccounts(data []byte) ([]Account, error) {
	var accts []Account
	err := json.Unmarshal(data, &accts)
	return accts, err
}

// SendFiles copies files to a peer's Taildrop inbox. Progress output is
// turned off so the result is a clean outcome; the UI shows a spinner.
func (c *Client) SendFiles(ctx context.Context, paths []string, target string) error {
	if len(paths) == 0 {
		return fmt.Errorf("tailscale file cp: no files given")
	}
	args := []string{"file", "cp", "--update-interval=0"}
	args = append(args, paths...)
	args = append(args, target+":")
	_, err := c.RunTimeout(ctx, 15*time.Minute, args...)
	return err
}

// ReceiveFiles moves files out of the Taildrop inbox into dir. conflict is
// skip, overwrite, or rename. It returns the CLI's output (one line per file).
func (c *Client) ReceiveFiles(ctx context.Context, dir, conflict string) (string, error) {
	out, err := c.RunTimeout(ctx, 5*time.Minute, "file", "get", "--conflict="+conflict, dir)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// Accounts lists the logged-in accounts. Account switching is alpha in the CLI.
func (c *Client) Accounts(ctx context.Context) ([]Account, error) {
	out, err := c.Run(ctx, "switch", "--list", "--json")
	if err != nil {
		return nil, err
	}
	return ParseAccounts(out)
}

// SwitchAccount makes the account with the given ID the active one.
func (c *Client) SwitchAccount(ctx context.Context, id string) error {
	_, err := c.RunTimeout(ctx, 30*time.Second, "switch", id)
	return err
}

// RemoveAccount removes an account from this machine. It can be re-added by logging in.
func (c *Client) RemoveAccount(ctx context.Context, id string) error {
	_, err := c.RunTimeout(ctx, 30*time.Second, "switch", "remove", id)
	return err
}
