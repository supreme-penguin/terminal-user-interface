package tailscale

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestParseStatus(t *testing.T) {
	s, err := ParseStatus(fixture(t, "status.json"))
	if err != nil {
		t.Fatalf("ParseStatus: %v", err)
	}
	if s.BackendState != "Running" || s.Self == nil || s.Self.HostName != "laptop" {
		t.Fatalf("unexpected status: %+v", s)
	}
	if len(s.Machines()) != 2 {
		t.Fatalf("want 2 peers, got %d", len(s.Machines()))
	}
	srv := s.Peer["nPEER1"]
	if !srv.ExitNode || srv.RxBytes != 2048 || srv.TxBytes != 4096 {
		t.Errorf("peer fields wrong: %+v", srv)
	}
	if srv.LastSeen.Year() != 2026 {
		t.Errorf("LastSeen not parsed: %v", srv.LastSeen)
	}
}

func TestParsePrefs(t *testing.T) {
	p, err := ParsePrefs(fixture(t, "prefs.json"))
	if err != nil {
		t.Fatalf("ParsePrefs: %v", err)
	}
	if !p.AcceptDNS || p.Hostname != "laptop" || p.NetfilterMode != "on" || p.Operator != "alice" {
		t.Errorf("unexpected prefs: %+v", p)
	}
}

func TestStripNonJSON(t *testing.T) {
	in := []byte("# Warning: unstable\n2026/01/01 log line\n{\"a\":1}\n")
	if got := string(StripNonJSON(in)); got != "{\"a\":1}\n" {
		t.Errorf("got %q", got)
	}
	if got := string(StripNonJSON([]byte(`{"b":2}`))); got != `{"b":2}` {
		t.Errorf("pure JSON changed: %q", got)
	}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		name string
		res  Result
		err  error
		want Kind
	}{
		{"ok", Result{}, nil, KindUnknown /* unused */},
		{"not installed", Result{}, exec.ErrNotFound, KindNotInstalled},
		{"timeout", Result{}, context.DeadlineExceeded, KindTimeout},
		{"daemon down", Result{ExitCode: 1, Stderr: []byte("failed to connect to local tailscaled")}, nil, KindDaemonDown},
		{"permission", Result{ExitCode: 1, Stderr: []byte("Access denied: permission denied")}, nil, KindPermission},
		{"needs login", Result{ExitCode: 1, Stderr: []byte("needs login")}, nil, KindNeedsLogin},
		{"risk", Result{ExitCode: 1, Stderr: []byte("use --accept-risk=lose-ssh")}, nil, KindRiskPrompt},
		{"unknown", Result{ExitCode: 1, Stderr: []byte("something else")}, nil, KindUnknown},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Classify([]string{"status"}, c.res, c.err)
			if c.name == "ok" {
				if err != nil {
					t.Fatalf("want nil, got %v", err)
				}
				return
			}
			var te *Error
			if !errors.As(err, &te) || te.Kind != c.want {
				t.Fatalf("want kind %v, got %v", c.want, err)
			}
		})
	}
}

func TestClientStatusUsesFake(t *testing.T) {
	fake := &FakeRunner{Responses: map[string]Result{
		"status --json": {Stdout: fixture(t, "status.json")},
	}}
	c := &Client{Runner: fake, Timeout: time.Second}
	s, err := c.Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if s.MagicDNSSuffix != "example.ts.net" {
		t.Errorf("bad status: %+v", s)
	}
	if len(fake.Calls) != 1 || strings.Join(fake.Calls[0], " ") != "status --json" {
		t.Errorf("calls: %v", fake.Calls)
	}
}

func TestClientReportsDaemonDown(t *testing.T) {
	fake := &FakeRunner{Responses: map[string]Result{
		"get --json": {ExitCode: 1, Stderr: []byte("failed to connect to local tailscaled")},
	}}
	_, err := (&Client{Runner: fake}).Prefs(context.Background())
	var te *Error
	if !errors.As(err, &te) || te.Kind != KindDaemonDown {
		t.Fatalf("want daemon-down error, got %v", err)
	}
	if te.Hint() == "" {
		t.Error("daemon-down error should carry a hint")
	}
}

func TestClientIPsSplitsLines(t *testing.T) {
	fake := &FakeRunner{Responses: map[string]Result{
		"ip": {Stdout: []byte("100.64.0.1\nfd7a::1\n")},
	}}
	ips, err := (&Client{Runner: fake}).IPs(context.Background())
	if err != nil || len(ips) != 2 || ips[1] != "fd7a::1" {
		t.Fatalf("ips=%v err=%v", ips, err)
	}
}

func TestExecRunnerMissingBinary(t *testing.T) {
	_, err := ExecRunner{Binary: "definitely-not-a-real-binary-xyz"}.Run(context.Background(), "status")
	if err == nil || !errors.Is(err, exec.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
