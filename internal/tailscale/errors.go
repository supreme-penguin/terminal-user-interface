package tailscale

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Kind classifies a failed CLI call so the UI can show a useful next step.
type Kind int

const (
	KindUnknown      Kind = iota // anything not recognised
	KindNotInstalled             // the tailscale binary is not on PATH
	KindTimeout                  // the call exceeded its deadline (often: tailscaled stopped)
	KindDaemonDown               // tailscaled is not reachable
	KindPermission               // the user lacks rights (needs root or --operator)
	KindNeedsLogin               // the node is logged out
	KindRiskPrompt               // the command needs --accept-risk to proceed
)

// String returns a short label for the kind.
func (k Kind) String() string {
	switch k {
	case KindNotInstalled:
		return "not installed"
	case KindTimeout:
		return "timeout"
	case KindDaemonDown:
		return "daemon down"
	case KindPermission:
		return "permission denied"
	case KindNeedsLogin:
		return "needs login"
	case KindRiskPrompt:
		return "risk confirmation required"
	default:
		return "unknown"
	}
}

// Error is a failed CLI call.
type Error struct {
	Kind   Kind
	Args   []string
	Stderr string
	Err    error // underlying error, may be nil
}

func (e *Error) Error() string {
	msg := fmt.Sprintf("tailscale %s: %s", strings.Join(e.Args, " "), e.Kind)
	if s := strings.TrimSpace(e.Stderr); s != "" {
		msg += ": " + firstLine(s)
	}
	return msg
}

// Detail is the short label for the failure. An unrecognised failure has no
// useful label, so it is the first line the CLI printed instead.
func (e *Error) Detail() string {
	if e.Kind != KindUnknown {
		return e.Kind.String()
	}
	if s := strings.TrimSpace(e.Stderr); s != "" {
		return firstLine(s)
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return "unknown failure"
}

// Unwrap exposes the underlying error.
func (e *Error) Unwrap() error { return e.Err }

// Hint returns a suggested next step for the user, or "" if none applies.
func (e *Error) Hint() string {
	switch e.Kind {
	case KindNotInstalled:
		return "Install Tailscale and make sure `tailscale` is on your PATH."
	case KindTimeout, KindDaemonDown:
		return "Start the Tailscale service (tailscaled) and try again."
	case KindPermission:
		return "Run as root, or ask an admin to set `tailscale set --operator=<you>`."
	case KindNeedsLogin:
		return "Run `tailscale up` to log in."
	case KindRiskPrompt:
		return "Confirm the risk, then retry with --accept-risk."
	default:
		return ""
	}
}

// Classify turns a raw runner outcome into an *Error, or nil on success.
// The stderr patterns are best-effort matches against the CLI's messages;
// anything unmatched is KindUnknown and keeps the raw stderr.
func Classify(args []string, res Result, runErr error) error {
	if runErr == nil && res.ExitCode == 0 {
		return nil
	}
	stderr := string(res.Stderr)
	e := &Error{Args: args, Stderr: stderr, Err: runErr}

	switch {
	case errors.Is(runErr, exec.ErrNotFound):
		e.Kind = KindNotInstalled
	case errors.Is(runErr, context.DeadlineExceeded):
		e.Kind = KindTimeout
	case errors.Is(runErr, context.Canceled):
		e.Kind = KindTimeout
	default:
		lower := strings.ToLower(stderr)
		switch {
		case strings.Contains(lower, "failed to connect to local tailscaled"),
			strings.Contains(lower, "tailscaled.sock"):
			e.Kind = KindDaemonDown
		case strings.Contains(lower, "permission denied"),
			strings.Contains(lower, "access denied"):
			e.Kind = KindPermission
		case strings.Contains(lower, "needs login"),
			strings.Contains(lower, "logged out"):
			e.Kind = KindNeedsLogin
		case strings.Contains(lower, "--accept-risk"):
			e.Kind = KindRiskPrompt
		default:
			e.Kind = KindUnknown
		}
	}
	return e
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
