package tailscale

import (
	"bytes"
	"encoding/json"
	"time"
)

// Status is the subset of `tailscale status --json` the app uses.
// Unknown fields are ignored, so newer CLI versions still decode.
type Status struct {
	Version        string
	BackendState   string
	AuthURL        string
	HaveNodeKey    bool
	TUN            bool
	TailscaleIPs   []string
	MagicDNSSuffix string
	Self           *Peer
	Peer           map[string]Peer
}

// Machines returns the peers a person would recognise as machines, leaving
// out the sharee nodes that `tailscale status` also hides.
func (s Status) Machines() []Peer {
	out := make([]Peer, 0, len(s.Peer))
	for _, p := range s.Peer {
		if !p.ShareeNode {
			out = append(out, p)
		}
	}
	return out
}

// Peer is one machine on the tailnet (Self is the local machine).
type Peer struct {
	ID             string
	HostName       string
	DNSName        string
	OS             string
	TailscaleIPs   []string
	Online         bool
	Active         bool
	ExitNode       bool
	ExitNodeOption bool
	ShareeNode     bool // infrastructure such as funnel ingress; `tailscale status` hides it
	Relay          string
	CurAddr        string
	RxBytes        int64
	TxBytes        int64
	LastSeen       time.Time
	LastHandshake  time.Time
	KeyExpiry      time.Time
}

// Prefs mirrors `tailscale get --json` (flat, kebab-case keys).
type Prefs struct {
	AcceptDNS                  bool   `json:"accept-dns"`
	AcceptRoutes               bool   `json:"accept-routes"`
	AdvertiseConnector         bool   `json:"advertise-connector"`
	AdvertiseExitNode          bool   `json:"advertise-exit-node"`
	AdvertiseRoutes            string `json:"advertise-routes"`
	AutoUpdate                 bool   `json:"auto-update"`
	ExitNode                   string `json:"exit-node"`
	ExitNodeAllowLANAccess     bool   `json:"exit-node-allow-lan-access"`
	Hostname                   string `json:"hostname"`
	NetfilterMode              string `json:"netfilter-mode"`
	Nickname                   string `json:"nickname"`
	Operator                   string `json:"operator"`
	RelayServerPort            string `json:"relay-server-port"`
	RelayServerStaticEndpoints string `json:"relay-server-static-endpoints"`
	ReportPosture              bool   `json:"report-posture"`
	ShieldsUp                  bool   `json:"shields-up"`
	SnatSubnetRoutes           bool   `json:"snat-subnet-routes"`
	SSH                        bool   `json:"ssh"`
	StatefulFiltering          bool   `json:"stateful-filtering"`
	UpdateCheck                bool   `json:"update-check"`
	Webclient                  bool   `json:"webclient"`
}

// ParseStatus decodes `tailscale status --json` output.
func ParseStatus(data []byte) (Status, error) {
	var s Status
	err := json.Unmarshal(data, &s)
	return s, err
}

// ParsePrefs decodes `tailscale get --json` output.
func ParsePrefs(data []byte) (Prefs, error) {
	var p Prefs
	err := json.Unmarshal(data, &p)
	return p, err
}

// StripNonJSON drops leading log or warning lines that some subcommands
// print before their JSON (for example `netcheck --format=json`), keeping
// everything from the first line that starts with '{' or '['.
func StripNonJSON(data []byte) []byte {
	offset := 0
	for _, line := range bytes.SplitAfter(data, []byte("\n")) {
		t := bytes.TrimSpace(line)
		if len(t) > 0 && (t[0] == '{' || t[0] == '[') {
			return data[offset:]
		}
		offset += len(line)
	}
	return data
}
