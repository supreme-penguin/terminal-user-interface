package tailscale

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// ValidTarget reports whether s can safely be passed as a host argument.
// A leading dash would be read as a flag, so it is refused.
func ValidTarget(s string) bool {
	s = strings.TrimSpace(s)
	return s != "" && !strings.HasPrefix(s, "-") && !strings.ContainsAny(s, " \t\n\r")
}

// ValidPort reports whether s is a TCP port number from 1 to 65535.
func ValidPort(s string) bool {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	return err == nil && n >= 1 && n <= 65535
}

// SSHCommand builds `tailscale ssh <target>` for an interactive session. The
// caller runs it with tea.ExecProcess so it gets the real terminal.
func SSHCommand(target string) (*exec.Cmd, error) {
	if !ValidTarget(target) {
		return nil, fmt.Errorf("invalid host %q", target)
	}
	return exec.Command(DefaultBinary, "ssh", target), nil
}

// NCCommand builds `tailscale nc <host> <port>`, which connects stdin and
// stdout to a port on a peer. Run it interactively like SSHCommand.
func NCCommand(host, port string) (*exec.Cmd, error) {
	if !ValidTarget(host) {
		return nil, fmt.Errorf("invalid host %q", host)
	}
	if !ValidPort(port) {
		return nil, fmt.Errorf("invalid port %q", port)
	}
	return exec.Command(DefaultBinary, "nc", host, strings.TrimSpace(port)), nil
}
