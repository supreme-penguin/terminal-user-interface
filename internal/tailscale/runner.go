// Package tailscale wraps the `tailscale` command-line client. It has no UI
// imports: the UI talks to it through the Client type, and tests substitute a
// fake Runner so no real tailnet is touched.
package tailscale

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"time"
)

// DefaultBinary is the executable name looked up on PATH.
const DefaultBinary = "tailscale"

// DefaultTimeout bounds every CLI call. A stopped tailscaled makes the CLI
// block rather than fail, so an unbounded call would freeze the UI.
const DefaultTimeout = 5 * time.Second

// Result is the outcome of one CLI invocation.
type Result struct {
	Stdout   []byte
	Stderr   []byte
	ExitCode int
}

// Runner executes the tailscale CLI with the given arguments.
// It returns an error only when the process could not be run or the context
// ended; a non-zero exit status is reported in Result.ExitCode.
type Runner interface {
	Run(ctx context.Context, args ...string) (Result, error)
}

// ExecRunner runs the real tailscale binary.
type ExecRunner struct {
	Binary string // defaults to DefaultBinary when empty
}

// Run implements Runner using os/exec.
func (r ExecRunner) Run(ctx context.Context, args ...string) (Result, error) {
	bin := r.Binary
	if bin == "" {
		bin = DefaultBinary
	}
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	res := Result{Stdout: stdout.Bytes(), Stderr: stderr.Bytes()}
	if err == nil {
		return res, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		res.ExitCode = exitErr.ExitCode()
		return res, nil
	}
	return res, err
}
