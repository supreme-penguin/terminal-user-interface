package tailscale

import (
	"context"
	"strings"
	"testing"
)

// readOnlyVerbs lists the subcommands the palette may ever run, and for each
// one the second word that is allowed (empty means any).
var readOnlyVerbs = map[string][]string{
	"status": nil, "version": nil, "whoami": nil, "ip": nil, "netcheck": nil,
	"whois": nil, "licenses": nil,
	"dns":       {"status", "query"},
	"metrics":   {"print"},
	"exit-node": {"list", "suggest"},
	"lock":      {"status", "log"},
	"service":   {"list"},
	"serve":     {"status"},
	"funnel":    {"status"},
	"drive":     {"list"},
	"switch":    {"--list"},
}

func TestPaletteCommandsAreReadOnly(t *testing.T) {
	for _, c := range ReadOnlyCommands {
		if len(c.Args) == 0 {
			t.Fatalf("%q has no arguments", c.Name)
		}
		verb := c.Args[0]
		seconds, known := readOnlyVerbs[verb]
		if !known {
			t.Errorf("%q: verb %q is not on the read-only list", c.Name, verb)
			continue
		}
		if len(seconds) > 0 {
			if len(c.Args) < 2 || !contains(seconds, c.Args[1]) {
				t.Errorf("%q: second word must be one of %v, got %v", c.Name, seconds, c.Args)
			}
		}
		for _, a := range c.Args {
			if strings.HasPrefix(a, "--") && !readOnlyFlags[a] {
				t.Errorf("%q: flag %q is not allowed in the palette", c.Name, a)
			}
		}
	}
}

// readOnlyFlags are the only flags the palette commands may pass.
var readOnlyFlags = map[string]bool{"--format=json": true, "--list": true}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func TestArgCommandValidatesValue(t *testing.T) {
	var whois Command
	for _, c := range ReadOnlyCommands {
		if c.Name == "whois" {
			whois = c
		}
	}
	if got, ok := ArgCommand(whois, "100.64.0.2"); !ok || got.Args[len(got.Args)-1] != "100.64.0.2" {
		t.Fatalf("valid value not appended: %v %v", got.Args, ok)
	}
	if _, ok := ArgCommand(whois, "--json"); ok {
		t.Fatal("a value starting with a dash must be refused")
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
