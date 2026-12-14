package tailscale

import (
	"context"
	"strings"
	"time"
)

// Command is a read-only CLI command the command palette may run.
type Command struct {
	Name    string        // label shown in the palette
	Args    []string      // arguments after "tailscale"
	Desc    string        // one line for the palette
	Timeout time.Duration // zero means DefaultTimeout
	ArgHint string        // non-empty: the palette asks for one value, appended to Args
}

// ReadOnlyCommands is the fixed list the palette runs. Every entry must be
// read-only; palette_test.go enforces that, so a write command cannot be
// added here without failing the tests.
var ReadOnlyCommands = []Command{
	{Name: "status", Args: []string{"status"}, Desc: "Full status, including peers"},
	{Name: "version", Args: []string{"version"}, Desc: "Client and daemon version"},
	{Name: "whoami", Args: []string{"whoami"}, Desc: "This machine and its identity"},
	{Name: "ip", Args: []string{"ip"}, Desc: "This machine's Tailscale addresses"},
	{Name: "netcheck", Args: []string{"netcheck"}, Desc: "Network conditions (slow)", Timeout: 30 * time.Second},
	{Name: "dns status", Args: []string{"dns", "status"}, Desc: "DNS configuration"},
	{Name: "metrics", Args: []string{"metrics", "print"}, Desc: "Client metrics (Prometheus text)"},
	{Name: "exit-node list", Args: []string{"exit-node", "list"}, Desc: "Machines offering to be exit nodes"},
	{Name: "lock status", Args: []string{"lock", "status"}, Desc: "Tailnet lock state"},
	{Name: "service list", Args: []string{"service", "list"}, Desc: "Tailscale Services this node can reach"},
	{Name: "lock log", Args: []string{"lock", "log"}, Desc: "Tailnet lock change history"},
	{Name: "exit-node suggest", Args: []string{"exit-node", "suggest"}, Desc: "Best available exit node"},
	{Name: "serve status", Args: []string{"serve", "status"}, Desc: "Current serve configuration"},
	{Name: "funnel status", Args: []string{"funnel", "status"}, Desc: "Current funnel (public) configuration"},
	{Name: "drive list", Args: []string{"drive", "list"}, Desc: "Folders shared with the tailnet"},
	{Name: "switch --list", Args: []string{"switch", "--list"}, Desc: "Logged-in accounts"},
	{Name: "licenses", Args: []string{"licenses"}, Desc: "Open source license notices (long)"},
	{Name: "whois", Args: []string{"whois"}, Desc: "Who owns a Tailscale IP", ArgHint: "IP address"},
	{Name: "dns query", Args: []string{"dns", "query"}, Desc: "Resolve a name with the Tailscale resolver", ArgHint: "name"},
}

// ArgCommand returns the command with the given value appended to its
// arguments. The value must pass ValidTarget, so it cannot be read as a flag.
func ArgCommand(c Command, value string) (Command, bool) {
	if c.ArgHint == "" {
		return c, true
	}
	if !ValidTarget(value) {
		return c, false
	}
	out := c
	out.Args = append(append([]string{}, c.Args...), strings.TrimSpace(value))
	return out, true
}

// Output is what a palette command printed, with its exit status. Non-zero
// exits are normal for some commands, so they are reported, not treated as errors.
type Output struct {
	Text     string
	ExitCode int
}

// RunReadOnly runs one palette command and returns its output. An error is
// returned only when the command could not run (missing binary, timeout).
func (c *Client) RunReadOnly(ctx context.Context, cmd Command) (Output, error) {
	timeout := cmd.Timeout
	if timeout == 0 {
		timeout = DefaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	res, err := c.Runner.Run(ctx, cmd.Args...)
	if err != nil {
		return Output{}, Classify(cmd.Args, res, err)
	}
	text := strings.TrimSpace(string(res.Stdout))
	if s := strings.TrimSpace(string(res.Stderr)); s != "" {
		if text != "" {
			text += "\n"
		}
		text += s
	}
	return Output{Text: text, ExitCode: res.ExitCode}, nil
}
