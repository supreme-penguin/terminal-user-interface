package ui

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"terminal-user-interface/internal/tailscale"
)

type netcheckMsg struct {
	report  tailscale.Netcheck
	regions map[string]string // DERP region ID -> name; nil if unavailable
	err     error
}

type dnsMsg struct {
	text string
	err  error
}

// diagnosticsTab runs on-demand checks: netcheck (network conditions) and
// DNS status. Both are slow or noisy, so they run only when asked.
type diagnosticsTab struct {
	client *tailscale.Client
	keys   keyMap

	netBusy bool
	net     *tailscale.Netcheck
	regions map[string]string
	netAt   time.Time
	netErr  error

	dnsBusy bool
	dns     string
	dnsAt   time.Time
	dnsErr  error

	body scrollArea
}

func newDiagnostics(client *tailscale.Client, keys keyMap) diagnosticsTab {
	return diagnosticsTab{client: client, keys: keys}
}

func (d diagnosticsTab) title() string { return "Diagnostics" }

func (d diagnosticsTab) help() []key.Binding {
	return []key.Binding{d.keys.Netcheck, d.keys.DNS, d.keys.Page}
}

func (d diagnosticsTab) resize(width, height int) tab {
	d.body.setSize(width, height)
	d.body.setText(d.report())
	return d
}

func (d diagnosticsTab) update(msg tea.Msg) (tab, tea.Cmd) {
	d, cmd := d.handle(msg)
	d.body.setText(d.report())
	return d, cmd
}

func (d diagnosticsTab) handle(msg tea.Msg) (diagnosticsTab, tea.Cmd) {
	switch msg := msg.(type) {
	case netcheckMsg:
		d.netBusy = false
		d.netErr = msg.err
		if msg.err == nil {
			r := msg.report
			d.net = &r
			d.netAt = time.Now()
			if msg.regions != nil {
				d.regions = msg.regions
			}
		}
		return d, nil

	case dnsMsg:
		d.dnsBusy = false
		d.dnsErr = msg.err
		d.dns = msg.text
		d.dnsAt = time.Now()
		return d, nil

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, d.keys.Netcheck) && !d.netBusy:
			d.netBusy = true
			return d, d.runNetcheck()
		case key.Matches(msg, d.keys.DNS) && !d.dnsBusy:
			d.dnsBusy = true
			return d, d.runDNS()
		case key.Matches(msg, d.keys.Up):
			d.body.vp.ScrollUp(1)
		case key.Matches(msg, d.keys.Down):
			d.body.vp.ScrollDown(1)
		default:
			d.body.update(msg, d.keys)
		}

	case tea.MouseMsg:
		d.body.update(msg, d.keys)
	}
	return d, nil
}

func (d diagnosticsTab) runNetcheck() tea.Cmd {
	client := d.client
	return func() tea.Msg {
		r, err := client.Netcheck(context.Background())
		if err != nil {
			return netcheckMsg{err: err}
		}
		// Names only make the report readable, so a failure here is ignored.
		regions, _ := client.DERPRegions(context.Background())
		return netcheckMsg{report: r, regions: regions}
	}
}

func (d diagnosticsTab) runDNS() tea.Cmd {
	client := d.client
	return func() tea.Msg {
		text, err := client.DNSStatus(context.Background())
		return dnsMsg{text: text, err: err}
	}
}

func (d diagnosticsTab) view(_ snapshot) string { return d.body.view() }

// report is the full text of the tab; the scroll area shows part of it.
func (d diagnosticsTab) report() string {
	var b strings.Builder

	b.WriteString(styles.Title.Render("Netcheck"))
	b.WriteString(checkedAt(d.netAt))
	b.WriteString("\n")
	switch {
	case d.netBusy:
		b.WriteString(styles.Subtitle.Render("Checking network conditions…"))
	case d.netErr != nil:
		b.WriteString(errorText(d.netErr))
	case d.net == nil:
		b.WriteString(styles.Subtitle.Render("Press n to check network conditions."))
	default:
		b.WriteString(netcheckText(*d.net, d.regions))
	}

	b.WriteString("\n\n")
	b.WriteString(styles.Title.Render("DNS status"))
	b.WriteString(checkedAt(d.dnsAt))
	b.WriteString("\n")
	switch {
	case d.dnsBusy:
		b.WriteString(styles.Subtitle.Render("Reading DNS status…"))
	case d.dnsErr != nil:
		b.WriteString(errorText(d.dnsErr))
	case d.dns == "":
		b.WriteString(styles.Subtitle.Render("Press d to read DNS status."))
	default:
		b.WriteString(expandTabs(d.dns))
	}
	return b.String()
}

// netcheckText summarises a netcheck report for the tab.
func netcheckText(n tailscale.Netcheck, regions map[string]string) string {
	region := func(id string) string {
		if name := regions[id]; name != "" {
			return name
		}
		return "region " + id
	}
	preferred := "none"
	if n.PreferredDERP != 0 {
		preferred = region(strconv.Itoa(n.PreferredDERP))
	}
	rows := [][2]string{
		{"UDP", yesNo(n.UDP)},
		{"IPv4", yesNo(n.IPv4)},
		{"IPv6", yesNo(n.IPv6)},
		{"Captive portal", yesNo(n.CaptivePortal)},
		{"Nearest relay", preferred},
	}
	var b strings.Builder
	for _, r := range rows {
		b.WriteString(styles.Label.Render(fmt.Sprintf("%-16s", r[0])))
		b.WriteString(styles.Value.Render(r[1]))
		b.WriteString("\n")
	}
	lats := n.RegionLatencies()
	if len(lats) > 0 {
		b.WriteString(styles.Label.Render("Fastest relays"))
		b.WriteString("\n")
		for i, l := range lats {
			if i == 3 {
				break
			}
			b.WriteString(styles.Value.Render(fmt.Sprintf("  %-22s %s", region(l.Region), l.Latency.Round(time.Millisecond))))
			b.WriteString("\n")
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// checkedAt says when a result was read, or "" if there is none yet.
func checkedAt(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return styles.Subtitle.Render("  checked at " + t.Format("15:04:05"))
}

func yesNo(v bool) string {
	if v {
		return "yes"
	}
	return "no"
}

// capturing is false: this tab takes no typed text.
func (d diagnosticsTab) capturing() bool { return false }
