package tailscale

import (
	"context"
	"encoding/json"
	"regexp"
	"sort"
	"strings"
	"time"
)

// ServeConfig is the subset of `tailscale serve status --json` the app shows.
// Funnel status uses the same shape; AllowFunnel marks hosts exposed publicly.
type ServeConfig struct {
	Web         map[string]WebConfig `json:"Web"`
	AllowFunnel map[string]bool      `json:"AllowFunnel"`
}

// WebConfig holds the path handlers for one host:port.
type WebConfig struct {
	Handlers map[string]Handler `json:"Handlers"`
}

// Handler is what a path serves: a proxied local URL, or static text.
type Handler struct {
	Proxy string `json:"Proxy"`
	Text  string `json:"Text"`
}

// Entry is one flattened serve mapping for display.
type Entry struct {
	Host   string // host:port as served
	Path   string
	Target string // proxy URL or "text"
	Funnel bool   // reachable from the public internet
}

// Entries flattens the config to one row per host and path, sorted.
func (c ServeConfig) Entries() []Entry {
	var out []Entry
	for host, w := range c.Web {
		for path, h := range w.Handlers {
			target := h.Proxy
			if target == "" && h.Text != "" {
				target = "text"
			}
			out = append(out, Entry{Host: host, Path: path, Target: target, Funnel: c.AllowFunnel[host]})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Host != out[j].Host {
			return out[i].Host < out[j].Host
		}
		return out[i].Path < out[j].Path
	})
	return out
}

// ParseServeConfig decodes `serve status --json` or `funnel status --json`.
func ParseServeConfig(data []byte) (ServeConfig, error) {
	var c ServeConfig
	err := json.Unmarshal(data, &c)
	return c, err
}

// ServeStatus returns the current serve configuration.
func (c *Client) ServeStatus(ctx context.Context) (ServeConfig, error) {
	out, err := c.Run(ctx, "serve", "status", "--json")
	if err != nil {
		return ServeConfig{}, err
	}
	return ParseServeConfig(out)
}

// ServeStart exposes a local port on the tailnet in the background, or on the
// public internet when funnel is true. port must be a valid port number.
func (c *Client) ServeStart(ctx context.Context, port string, funnel bool) error {
	if !ValidPort(port) {
		return errInvalidPort(port)
	}
	verb := "serve"
	if funnel {
		verb = "funnel"
	}
	_, err := c.RunTimeout(ctx, 30*time.Second, verb, "--bg", strings.TrimSpace(port))
	return err
}

// ServeReset removes all serve (or funnel) configuration on this node.
func (c *Client) ServeReset(ctx context.Context, funnel bool) error {
	verb := "serve"
	if funnel {
		verb = "funnel"
	}
	_, err := c.RunTimeout(ctx, 30*time.Second, verb, "reset")
	return err
}

// CertFiles fetches a TLS certificate for domain and writes it to certFile
// and keyFile. Both paths must be given so nothing lands in the working directory.
func (c *Client) CertFiles(ctx context.Context, domain, certFile, keyFile string) error {
	if !ValidTarget(domain) || !ValidTarget(certFile) || !ValidTarget(keyFile) {
		return errInvalidArg("cert arguments")
	}
	_, err := c.RunTimeout(ctx, 60*time.Second,
		"cert", "--cert-file", certFile, "--key-file", keyFile, domain)
	return err
}

// shareNameRE matches names Taildrive accepts: lowercase letters, underscore,
// parentheses, and spaces. The CLI lowercases names, so the check is on the lowered form.
var shareNameRE = regexp.MustCompile(`^[a-z_() ]+$`)

// ValidShareName reports whether name is a legal Taildrive share name.
func ValidShareName(name string) bool {
	name = strings.TrimSpace(strings.ToLower(name))
	return name != "" && shareNameRE.MatchString(name)
}

// DriveList returns the human-readable output of `tailscale drive list`.
func (c *Client) DriveList(ctx context.Context) (string, error) {
	out, err := c.Run(ctx, "drive", "list")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// Share is one folder shared through Taildrive.
type Share struct {
	Name string
	Path string
}

var columnGap = regexp.MustCompile(`\s{2,}`)

// ParseShares reads the table printed by `tailscale drive list`: an optional
// header and rule, then one row per share with columns at least two spaces
// apart. It returns nil if any row does not look like that, so the caller can
// show the raw text instead of a wrong list.
func ParseShares(text string) []Share {
	var out []Share
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		cols := columnGap.Split(line, -1)
		if len(cols) < 2 {
			return nil
		}
		if len(out) == 0 && (cols[0] == "name" && cols[1] == "path" || strings.Trim(line, "- ") == "") {
			continue
		}
		if !ValidShareName(cols[0]) {
			return nil
		}
		out = append(out, Share{Name: cols[0], Path: cols[1]})
	}
	return out
}

// DriveShare shares dir under name. name must pass ValidShareName.
func (c *Client) DriveShare(ctx context.Context, name, dir string) error {
	if !ValidShareName(name) {
		return errInvalidArg("share name " + name)
	}
	// A folder may contain spaces; only a leading dash is unsafe.
	if dir == "" || strings.HasPrefix(dir, "-") {
		return errInvalidArg("path " + dir)
	}
	_, err := c.RunTimeout(ctx, 30*time.Second, "drive", "share", strings.TrimSpace(name), dir)
	return err
}

// DriveUnshare stops sharing name.
func (c *Client) DriveUnshare(ctx context.Context, name string) error {
	if !ValidShareName(name) {
		return errInvalidArg("share name " + name)
	}
	_, err := c.RunTimeout(ctx, 30*time.Second, "drive", "unshare", strings.TrimSpace(name))
	return err
}
