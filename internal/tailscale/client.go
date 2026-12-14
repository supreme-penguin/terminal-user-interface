package tailscale

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// Client runs typed tailscale commands through a Runner. Each call gets its
// own deadline, so a stopped daemon cannot hang the caller.
type Client struct {
	Runner  Runner
	Timeout time.Duration // zero means DefaultTimeout
}

// NewClient returns a Client that runs the real CLI with the default timeout.
func NewClient() *Client {
	return &Client{Runner: ExecRunner{}, Timeout: DefaultTimeout}
}

// Run executes args with the client's timeout and returns stdout.
// Failures are *Error values.
func (c *Client) Run(ctx context.Context, args ...string) ([]byte, error) {
	timeout := c.Timeout
	if timeout == 0 {
		timeout = DefaultTimeout
	}
	return c.RunTimeout(ctx, timeout, args...)
}

// RunTimeout is Run with an explicit deadline, for slow commands such as netcheck.
func (c *Client) RunTimeout(ctx context.Context, timeout time.Duration, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	res, err := c.Runner.Run(ctx, args...)
	if cerr := Classify(args, res, err); cerr != nil {
		return nil, cerr
	}
	return res.Stdout, nil
}

// Status returns `tailscale status --json`.
func (c *Client) Status(ctx context.Context) (Status, error) {
	out, err := c.Run(ctx, "status", "--json")
	if err != nil {
		return Status{}, err
	}
	return ParseStatus(out)
}

// Prefs returns `tailscale get --json`.
func (c *Client) Prefs(ctx context.Context) (Prefs, error) {
	out, err := c.Run(ctx, "get", "--json")
	if err != nil {
		return Prefs{}, err
	}
	return ParsePrefs(out)
}

// Version returns the first line of `tailscale version`.
func (c *Client) Version(ctx context.Context) (string, error) {
	out, err := c.Run(ctx, "version")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(firstLine(string(out))), nil
}

// IPs returns the local Tailscale addresses (`tailscale ip`).
func (c *Client) IPs(ctx context.Context) ([]string, error) {
	out, err := c.Run(ctx, "ip")
	if err != nil {
		return nil, err
	}
	var ips []string
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			ips = append(ips, l)
		}
	}
	return ips, nil
}

// FakeRunner is a Runner for tests. Responses are keyed by the joined
// arguments, for example "status --json". Every call is recorded.
type FakeRunner struct {
	mu        sync.Mutex
	Responses map[string]Result
	Errors    map[string]error
	Calls     [][]string
}

// Run returns the canned response for args, or an error if none is set.
func (f *FakeRunner) Run(_ context.Context, args ...string) (Result, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls = append(f.Calls, append([]string(nil), args...))
	key := strings.Join(args, " ")
	if err, ok := f.Errors[key]; ok {
		return Result{}, err
	}
	if res, ok := f.Responses[key]; ok {
		return res, nil
	}
	return Result{}, fmt.Errorf("fake runner: no response for %q", key)
}
