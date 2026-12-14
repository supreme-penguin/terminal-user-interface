package tailscale

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Netcheck is the subset of `tailscale netcheck --format=json` the app shows.
type Netcheck struct {
	UDP                   bool
	IPv4                  bool
	IPv6                  bool
	CaptivePortal         bool
	MappingVariesByDestIP bool
	PreferredDERP         int
	GlobalV4              string
	RegionLatency         map[string]int64 // region ID -> latency in nanoseconds
}

// RegionLatencies returns the measured DERP regions, fastest first.
func (n Netcheck) RegionLatencies() []RegionLatency {
	out := make([]RegionLatency, 0, len(n.RegionLatency))
	for id, ns := range n.RegionLatency {
		out = append(out, RegionLatency{Region: id, Latency: time.Duration(ns)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Latency < out[j].Latency })
	return out
}

// RegionLatency is one DERP region's measured round-trip time.
type RegionLatency struct {
	Region  string
	Latency time.Duration
}

// ParseNetcheck decodes netcheck JSON. The CLI prints a warning line before
// the JSON, so non-JSON lines are skipped first.
func ParseNetcheck(data []byte) (Netcheck, error) {
	var n Netcheck
	err := json.Unmarshal(StripNonJSON(data), &n)
	return n, err
}

// Netcheck runs `tailscale netcheck --format=json`. It can take several seconds.
func (c *Client) Netcheck(ctx context.Context) (Netcheck, error) {
	out, err := c.RunTimeout(ctx, 30*time.Second, "netcheck", "--format=json")
	if err != nil {
		return Netcheck{}, err
	}
	return ParseNetcheck(out)
}

// ParseDERPRegions maps region IDs to names from `tailscale debug derp-map`.
func ParseDERPRegions(data []byte) (map[string]string, error) {
	var m struct {
		Regions map[string]struct{ RegionName string }
	}
	if err := json.Unmarshal(StripNonJSON(data), &m); err != nil {
		return nil, err
	}
	out := make(map[string]string, len(m.Regions))
	for id, r := range m.Regions {
		out[id] = r.RegionName
	}
	return out, nil
}

// DERPRegions returns the relay region names, keyed by region ID.
func (c *Client) DERPRegions(ctx context.Context) (map[string]string, error) {
	out, err := c.Run(ctx, "debug", "derp-map")
	if err != nil {
		return nil, err
	}
	return ParseDERPRegions(out)
}

// DNSStatus returns the human-readable output of `tailscale dns status`.
func (c *Client) DNSStatus(ctx context.Context) (string, error) {
	out, err := c.Run(ctx, "dns", "status")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// PingReply is one successful reply from `tailscale ping`.
type PingReply struct {
	Peer    string
	Addr    string // peer's Tailscale IP
	Via     string // "DERP(region)" or a direct ip:port
	Latency time.Duration
}

// PingResult is the parsed outcome of `tailscale ping`.
type PingResult struct {
	Replies  []PingReply
	Failures int    // lines reporting a timeout or no reply
	Raw      string // full output, kept for display
}

// Direct reports whether the last reply took a direct (non-relayed) path.
func (r PingResult) Direct() bool {
	if len(r.Replies) == 0 {
		return false
	}
	return !strings.HasPrefix(r.Replies[len(r.Replies)-1].Via, "DERP")
}

var pongRE = regexp.MustCompile(`pong from (\S+) \(([^)]+)\) via (.+?) in (\S+)`)

// ParsePing parses `tailscale ping` output.
func ParsePing(data []byte) PingResult {
	res := PingResult{Raw: strings.TrimSpace(string(data))}
	for _, line := range strings.Split(res.Raw, "\n") {
		if m := pongRE.FindStringSubmatch(line); m != nil {
			d, err := time.ParseDuration(m[4])
			if err != nil {
				continue
			}
			res.Replies = append(res.Replies, PingReply{Peer: m[1], Addr: m[2], Via: m[3], Latency: d})
			continue
		}
		l := strings.ToLower(line)
		if strings.Contains(l, "timeout") || strings.Contains(l, "no reply") {
			res.Failures++
		}
	}
	return res
}

// Ping runs `tailscale ping` against host with a bounded number of attempts.
// The CLI exits non-zero when nothing replies; with no replies and no
// parsable output that is a real failure, otherwise it is a normal result.
func (c *Client) Ping(ctx context.Context, host string) (PingResult, error) {
	args := []string{"ping", "--c", "3", "--timeout", "2s", host}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	res, err := c.Runner.Run(ctx, args...)
	if cerr := Classify(args, res, err); cerr != nil && err != nil {
		return PingResult{}, cerr
	}
	parsed := ParsePing(res.Stdout)
	if res.ExitCode != 0 && len(parsed.Replies) == 0 && parsed.Failures == 0 {
		return PingResult{}, Classify(args, res, nil)
	}
	return parsed, nil
}

// Summary is a one-line description of a ping result for the UI.
func (r PingResult) Summary() string {
	if len(r.Replies) == 0 {
		return fmt.Sprintf("no replies (%d failed)", r.Failures)
	}
	var total time.Duration
	for _, rep := range r.Replies {
		total += rep.Latency
	}
	avg := total / time.Duration(len(r.Replies))
	path := "direct"
	if !r.Direct() {
		path = "relayed via " + r.Replies[len(r.Replies)-1].Via
	}
	return fmt.Sprintf("%d/%d replies, avg %s, %s", len(r.Replies), len(r.Replies)+r.Failures, avg.Round(time.Millisecond), path)
}
