package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"terminal-user-interface/internal/tailscale"
)

type serveMsg struct {
	cfg tailscale.ServeConfig
	err error
}

type serveOpMsg struct {
	op   string
	err  error
	done string
}

// serveTab shows what this machine shares and starts or stops sharing. Every
// change is confirmed first. Funnel publishes a port on the public internet.
type serveTab struct {
	client *tailscale.Client
	keys   keyMap

	self     string // this node's MagicDNS name, for showing URLs
	loaded   bool
	fetching bool
	cfg      tailscale.ServeConfig
	err      error
	result   string

	listing scrollArea

	port   textinput.Model
	domain textinput.Model
	focus  int  // 0 = port, 1 = cert domain
	typing bool // a field has focus and takes typed keys
}

func newServe(client *tailscale.Client, keys keyMap) serveTab {
	port := newInput()
	port.Placeholder = "3000"
	port.CharLimit = 5
	port.Width = 8

	domain := newInput()
	domain.Placeholder = "this node's name"
	domain.CharLimit = 253
	domain.Width = 40
	return serveTab{client: client, keys: keys, port: port, domain: domain}
}

func (s serveTab) title() string { return "Serve" }

func (s serveTab) help() []key.Binding {
	return []key.Binding{s.keys.Move, s.keys.Edit, s.keys.Serve, s.keys.Funnel, s.keys.Cert, s.keys.Reset}
}

func (s serveTab) capturing() bool { return s.typing }

func (s serveTab) update(msg tea.Msg) (tab, tea.Cmd) {
	switch msg := msg.(type) {
	case statusMsg:
		if msg.err == nil && msg.status.Self != nil {
			s.self = strings.TrimSuffix(msg.status.Self.DNSName, ".")
			if s.domain.Value() == "" {
				s.domain.SetValue(s.self)
			}
		}
		if !s.loaded && !s.fetching {
			s.fetching = true
			return s, s.fetch()
		}
		return s, nil

	case refreshMsg:
		if s.fetching {
			return s, nil
		}
		s.fetching = true
		return s, s.fetch()

	case serveMsg:
		s.fetching = false
		s.loaded = true
		s.err = msg.err
		if msg.err == nil {
			s.cfg = msg.cfg
		}
		s.listing.setText(s.listText())
		return s, nil

	case serveOpMsg:
		if msg.err != nil {
			s.result = msg.op + " failed: " + describe(msg.err)
			return s, notifyError(s.result)
		}
		s.result = ""
		return s, tea.Batch(notify(msg.done), s.fetch())

	case tea.MouseMsg:
		s.listing.update(msg, s.keys)
		return s, nil

	case tea.KeyMsg:
		if s.typing {
			return s.onTypingKey(msg)
		}
		return s.onKey(msg)
	}
	return s, nil
}

func (s serveTab) fetch() tea.Cmd {
	client := s.client
	return func() tea.Msg {
		cfg, err := client.ServeStatus(context.Background())
		return serveMsg{cfg: cfg, err: err}
	}
}

func (s serveTab) onKey(msg tea.KeyMsg) (tab, tea.Cmd) {
	switch {
	case key.Matches(msg, s.keys.Up):
		if s.focus > 0 {
			s.focus--
		}
	case key.Matches(msg, s.keys.Down):
		if s.focus < 1 {
			s.focus++
		}
	case key.Matches(msg, s.keys.Edit):
		s.typing = true
		if s.focus == 0 {
			s.port.Focus()
		} else {
			s.domain.Focus()
			s.domain.CursorEnd()
		}
	case key.Matches(msg, s.keys.Serve):
		return s.confirmServe(false)
	case key.Matches(msg, s.keys.Funnel):
		return s.confirmServe(true)
	case key.Matches(msg, s.keys.Cert):
		return s.confirmCert()
	case key.Matches(msg, s.keys.Reset):
		client := s.client
		return s, openModal(&modal{
			title:       "Remove all serve and funnel settings?",
			lines:       s.resetLines(),
			confirmWord: "reset",
			onYes: func() tea.Cmd {
				return func() tea.Msg {
					return serveOpMsg{op: "reset", err: client.ServeReset(context.Background(), false), done: "Serve settings removed."}
				}
			},
		})
	default:
		s.listing.update(msg, s.keys)
	}
	return s, nil
}

func (s serveTab) onTypingKey(msg tea.KeyMsg) (tab, tea.Cmd) {
	if msg.Type == tea.KeyEnter || msg.Type == tea.KeyEsc {
		s.typing = false
		s.port.Blur()
		s.domain.Blur()
		return s, nil
	}
	s.result = "" // it described the old input
	var cmd tea.Cmd
	if s.focus == 0 {
		s.port, cmd = s.port.Update(msg)
	} else {
		s.domain, cmd = s.domain.Update(msg)
	}
	return s, cmd
}

// confirmServe validates the port and asks before sharing it.
func (s serveTab) confirmServe(funnel bool) (tab, tea.Cmd) {
	port := strings.TrimSpace(s.port.Value())
	if !tailscale.ValidPort(port) {
		s.result = "Enter a port number (1–65535) first."
		return s, nil
	}
	url := "https://" + s.selfName() + "/"
	client := s.client
	if funnel {
		return s, openModal(&modal{
			title: fmt.Sprintf("Make port %s PUBLIC on the internet?", port),
			lines: []string{
				"Anyone with the link can reach it without signing in to Tailscale.",
				"Address: " + url + " (funnel)",
			},
			confirmWord: port,
			onYes: func() tea.Cmd {
				return func() tea.Msg {
					return serveOpMsg{op: "funnel", err: client.ServeStart(context.Background(), port, true),
						done: "Port " + port + " is now public."}
				}
			},
		})
	}
	return s, openModal(&modal{
		title: fmt.Sprintf("Share port %s with your tailnet?", port),
		lines: []string{"Devices on your tailnet can reach it at " + url + "."},
		onYes: func() tea.Cmd {
			return func() tea.Msg {
				return serveOpMsg{op: "serve", err: client.ServeStart(context.Background(), port, false),
					done: "Port " + port + " is shared on your tailnet."}
			}
		},
	})
}

// resetLines names every address a reset would take down.
func (s serveTab) resetLines() []string {
	entries := s.cfg.Entries()
	if len(entries) == 0 {
		return []string{"Every port this machine shares will stop being reachable."}
	}
	lines := []string{"These addresses will stop working:"}
	for _, e := range entries {
		lines = append(lines, "  https://"+e.Host+e.Path)
	}
	return lines
}

// confirmCert asks before writing a certificate and key into ~/tailscale-certs.
func (s serveTab) confirmCert() (tab, tea.Cmd) {
	domain := strings.TrimSpace(s.domain.Value())
	if domain == "" || !tailscale.ValidTarget(domain) {
		s.result = "Enter a domain name first."
		return s, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		s.result = "Cannot find your home folder: " + err.Error()
		return s, nil
	}
	dir := filepath.Join(home, "tailscale-certs")
	certFile := filepath.Join(dir, domain+".crt")
	keyFile := filepath.Join(dir, domain+".key")
	client := s.client
	return s, openModal(&modal{
		title: "Fetch a TLS certificate?",
		lines: []string{
			"Domain: " + domain,
			"Writes: " + certFile,
			"        " + keyFile + " (private key)",
		},
		onYes: func() tea.Cmd {
			return func() tea.Msg {
				if err := os.MkdirAll(dir, 0o700); err != nil {
					return serveOpMsg{op: "cert", err: err}
				}
				return serveOpMsg{op: "cert", err: client.CertFiles(context.Background(), domain, certFile, keyFile),
					done: "Certificate written to " + dir + "."}
			}
		},
	})
}

func (s serveTab) selfName() string {
	if s.self != "" {
		return s.self
	}
	return "this-node"
}

func (s serveTab) view(_ snapshot) string {
	if !s.loaded {
		return styles.Subtitle.Render("Loading serve settings…")
	}

	var b strings.Builder
	b.WriteString(s.listing.view())
	b.WriteString("\n\n")
	row := func(i int, label string, in textinput.Model) {
		marker := "  "
		if s.focus == i {
			marker = styles.Selected.Render("› ")
		}
		b.WriteString(marker + styles.Label.Render(fmt.Sprintf("%-14s", label)) + in.View() + "\n")
	}
	row(0, "Port", s.port)
	row(1, "Cert domain", s.domain)

	b.WriteString("\n")
	if s.result != "" {
		b.WriteString(styles.Value.Render(s.result))
	} else {
		b.WriteString(styles.Subtitle.Render("s shares the port on your tailnet · f publishes it on the internet · c fetches a certificate."))
	}
	return strings.TrimRight(b.String(), "\n")
}

// shareFormRows is the space below the list in the Serve and Drive tabs: a
// blank line, two fields, a blank line, and up to two lines of text.
const shareFormRows = 6

func (s serveTab) resize(width, height int) tab {
	s.listing.setSize(width, height-shareFormRows)
	s.domain.Width = max(min(width-18, 60), 8)
	return s
}

// listText lists what this machine shares.
func (s serveTab) listText() string {
	var b strings.Builder
	if s.err != nil {
		b.WriteString(errorText(s.err))
		b.WriteString("\n\n")
	}

	entries := s.cfg.Entries()
	if len(entries) == 0 && s.err == nil {
		b.WriteString(styles.Subtitle.Render("Nothing is shared from this machine."))
	}
	for _, e := range entries {
		line := fmt.Sprintf("https://%s%s → %s", e.Host, e.Path, e.Target)
		if e.Funnel {
			b.WriteString(styles.Bad.Render("PUBLIC  "))
		} else {
			b.WriteString(styles.Good.Render("tailnet "))
		}
		b.WriteString(styles.Value.Render(line))
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
}
