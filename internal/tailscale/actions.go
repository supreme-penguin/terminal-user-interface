package tailscale

import (
	"context"
	"fmt"
	"time"
)

// Change is one preference to set, for example {Flag: "ssh", Value: "true"}.
// Flag is the name `tailscale set` accepts, without leading dashes.
type Change struct {
	Flag  string
	Value string
}

// SetArgs builds the argument list for `tailscale set`. acceptRisk, when
// non-empty, adds --accept-risk=<type> for changes the CLI would otherwise
// refuse, such as ones that can drop the current SSH session.
func SetArgs(changes []Change, acceptRisk string) []string {
	args := []string{"set"}
	for _, c := range changes {
		args = append(args, fmt.Sprintf("--%s=%s", c.Flag, c.Value))
	}
	if acceptRisk != "" {
		args = append(args, "--accept-risk="+acceptRisk)
	}
	return args
}

// Set applies preference changes. It is a no-op error if changes is empty.
func (c *Client) Set(ctx context.Context, changes []Change, acceptRisk string) error {
	if len(changes) == 0 {
		return fmt.Errorf("tailscale set: no changes")
	}
	_, err := c.RunTimeout(ctx, 15*time.Second, SetArgs(changes, acceptRisk)...)
	return err
}

// Up brings the network online without changing any settings.
func (c *Client) Up(ctx context.Context) error {
	_, err := c.RunTimeout(ctx, 30*time.Second, "up")
	return err
}

// Down disconnects from the tailnet, keeping the node key.
func (c *Client) Down(ctx context.Context) error {
	_, err := c.RunTimeout(ctx, 15*time.Second, "down")
	return err
}

// Logout disconnects and expires the node key; a later use needs a fresh login.
func (c *Client) Logout(ctx context.Context) error {
	_, err := c.RunTimeout(ctx, 15*time.Second, "logout")
	return err
}

// errInvalidPort and errInvalidArg report inputs refused before the CLI runs.
func errInvalidPort(s string) error   { return fmt.Errorf("invalid port %q", s) }
func errInvalidArg(what string) error { return fmt.Errorf("invalid %s", what) }
