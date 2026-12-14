package tailscale

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestParseNetcheckSkipsWarning(t *testing.T) {
	in := []byte("# Warning: this JSON format is not yet considered a stable interface\n" +
		"2026/01/01 portmap: log line\n" +
		`{"UDP": true, "IPv4": true, "IPv6": false, "PreferredDERP": 6, "RegionLatency": {"6": 12000000, "1": 181000000}}`)
	n, err := ParseNetcheck(in)
	if err != nil {
		t.Fatalf("ParseNetcheck: %v", err)
	}
	if !n.UDP || n.PreferredDERP != 6 {
		t.Fatalf("unexpected netcheck: %+v", n)
	}
	lats := n.RegionLatencies()
	if len(lats) != 2 || lats[0].Region != "6" || lats[0].Latency != 12*time.Millisecond {
		t.Errorf("latencies not sorted fastest-first: %+v", lats)
	}
}

func TestParsePingReplies(t *testing.T) {
	out := []byte("pong from server (100.64.0.2) via DERP(lhr) in 40ms\n" +
		"pong from server (100.64.0.2) via 203.0.113.5:41641 in 3ms\n" +
		"timeout waiting for reply\n")
	r := ParsePing(out)
	if len(r.Replies) != 2 {
		t.Fatalf("want 2 replies, got %d", len(r.Replies))
	}
	if r.Replies[0].Via != "DERP(lhr)" || r.Replies[0].Latency != 40*time.Millisecond {
		t.Errorf("first reply wrong: %+v", r.Replies[0])
	}
	if r.Failures != 1 {
		t.Errorf("failures = %d, want 1", r.Failures)
	}
	if !r.Direct() {
		t.Error("last reply was direct; Direct() should be true")
	}
	if !strings.Contains(r.Summary(), "2/3 replies") {
		t.Errorf("summary: %q", r.Summary())
	}
}

func TestPingNoReplyIsResultNotError(t *testing.T) {
	fake := &FakeRunner{Responses: map[string]Result{
		"ping --c 3 --timeout 2s 100.64.0.9": {ExitCode: 1, Stdout: []byte("timeout\ntimeout\ntimeout\n")},
	}}
	r, err := (&Client{Runner: fake}).Ping(context.Background(), "100.64.0.9")
	if err != nil {
		t.Fatalf("no-reply ping should be a result, got error %v", err)
	}
	if len(r.Replies) != 0 || r.Failures != 3 {
		t.Errorf("result: %+v", r)
	}
}

func TestPingNoOutputNonZeroIsError(t *testing.T) {
	fake := &FakeRunner{Responses: map[string]Result{
		"ping --c 3 --timeout 2s bad": {ExitCode: 1, Stderr: []byte("failed to connect to local tailscaled")},
	}}
	_, err := (&Client{Runner: fake}).Ping(context.Background(), "bad")
	if err == nil {
		t.Fatal("expected an error when ping fails with no output")
	}
}

func TestDNSStatusReturnsText(t *testing.T) {
	fake := &FakeRunner{Responses: map[string]Result{
		"dns status": {Stdout: []byte("\n=== status ===\nenabled.\n")},
	}}
	s, err := (&Client{Runner: fake}).DNSStatus(context.Background())
	if err != nil || !strings.Contains(s, "enabled.") {
		t.Fatalf("got %q, %v", s, err)
	}
}
