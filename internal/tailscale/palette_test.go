package tailscale

import (
	"context"
	"strings"
	"testing"
)

// readOnlyVerbs lists the subcommands the palette may ever run, and for each
// one the second word that is allowed (empty means any).
var readOnlyVerbs = map[string]string{
	"status": "", "version": "", "whoami": "", "ip": "", "netcheck": "",
	"dns": "status", "metrics": "print", "exit-node": "list",
	"lock": "status", "service": "list",
}

func TestPaletteCommandsAreReadOnly(t *testing.T) {
	for _, c := range ReadOnlyCommands {
		if len(c.Args) == 0 {
			t.Fatalf("%q has no arguments", c.Name)
		}
		verb := c.Args[0]
		second, known := readOnlyVerbs[verb]
		if !known {
			t.Errorf("%q: verb %q is not on the read-only list", c.Name, verb)
			continue
		}
		if second != "" && (len(c.Args) < 2 || c.Args[1] != second) {
			t.Errorf("%q: must be %s %s, got %v", c.Name, verb, second, c.Args)
		}
		for _, a := range c.Args {
			if strings.HasPrefix(a, "--") && a != "--format=json" {
				t.Errorf("%q: flag %q is not allowed in the palette", c.Name, a)
			}
		}
	}
}

func TestRunReadOnlyKeepsOutputOnNonZeroExit(t *testing.T) {
	fake := &FakeRunner{Responses: map[string]Result{
		"exit-node list": {ExitCode: 1, Stdout: []byte("no exit nodes found\n")},
	}}
	var cmd Command
	for _, c := range ReadOnlyCommands {
		if c.Name == "exit-node list" {
			cmd = c
		}
	}
	out, err := (&Client{Runner: fake}).RunReadOnly(context.Background(), cmd)
	if err != nil {
		t.Fatalf("non-zero exit should be output, not an error: %v", err)
	}
	if out.ExitCode != 1 || out.Text != "no exit nodes found" {
		t.Errorf("output = %+v", out)
	}
}
