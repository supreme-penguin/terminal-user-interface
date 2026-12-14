package tailscale

import (
	"context"
	"reflect"
	"testing"
)

const serveJSON = `{
 "Web": {
   "node.example.ts.net:443": {"Handlers": {"/": {"Proxy": "http://127.0.0.1:3000"}, "/docs": {"Text": "hi"}}}
 },
 "AllowFunnel": {"node.example.ts.net:443": true}
}`

func TestParseServeEntries(t *testing.T) {
	c, err := ParseServeConfig([]byte(serveJSON))
	if err != nil {
		t.Fatal(err)
	}
	got := c.Entries()
	if len(got) != 2 {
		t.Fatalf("want 2 entries, got %+v", got)
	}
	if got[0].Path != "/" || got[0].Target != "http://127.0.0.1:3000" || !got[0].Funnel {
		t.Errorf("root entry wrong: %+v", got[0])
	}
	if got[1].Target != "text" {
		t.Errorf("text handler should show as text: %+v", got[1])
	}
}

func TestServeStartArgsAndValidation(t *testing.T) {
	fake := &FakeRunner{Responses: map[string]Result{
		"serve --bg 3000":  {},
		"funnel --bg 3000": {},
	}}
	c := &Client{Runner: fake}
	if err := c.ServeStart(context.Background(), "3000", false); err != nil {
		t.Fatal(err)
	}
	if err := c.ServeStart(context.Background(), "3000", true); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(fake.Calls[1], []string{"funnel", "--bg", "3000"}) {
		t.Fatalf("funnel argv = %v", fake.Calls[1])
	}
	if err := c.ServeStart(context.Background(), "http", false); err == nil {
		t.Fatal("non-numeric port must be refused before the CLI runs")
	}
	if len(fake.Calls) != 2 {
		t.Fatalf("refused input still ran the CLI: %v", fake.Calls)
	}
}

func TestServeResetArgs(t *testing.T) {
	fake := &FakeRunner{Responses: map[string]Result{"funnel reset": {}}}
	if err := (&Client{Runner: fake}).ServeReset(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(fake.Calls[0], []string{"funnel", "reset"}) {
		t.Fatalf("argv = %v", fake.Calls[0])
	}
}

func TestShareNames(t *testing.T) {
	for _, ok := range []string{"docs", "My Docs", "team_(a)"} {
		if !ValidShareName(ok) {
			t.Errorf("%q should be valid", ok)
		}
	}
	for _, bad := range []string{"", "docs/2", "a;b", "x-y", "dots."} {
		if ValidShareName(bad) {
			t.Errorf("%q should be invalid", bad)
		}
	}
}

func TestDriveShareAndCertArgs(t *testing.T) {
	fake := &FakeRunner{Responses: map[string]Result{
		"drive share docs /home/u/Docs":                                         {},
		"cert --cert-file /tmp/c.crt --key-file /tmp/c.key node.example.ts.net": {},
	}}
	c := &Client{Runner: fake}
	if err := c.DriveShare(context.Background(), "docs", "/home/u/Docs"); err != nil {
		t.Fatal(err)
	}
	if err := c.CertFiles(context.Background(), "node.example.ts.net", "/tmp/c.crt", "/tmp/c.key"); err != nil {
		t.Fatal(err)
	}
	if err := c.DriveShare(context.Background(), "bad/name", "/x"); err == nil {
		t.Fatal("invalid share name must be refused")
	}
}

func TestParseShares(t *testing.T) {
	got := ParseShares("name     path             as\n----     ----             --\ndocs     /home/u/My Docs  u\nmy pics  /pics            u\n")
	if len(got) != 2 || got[0] != (Share{"docs", "/home/u/My Docs"}) || got[1] != (Share{"my pics", "/pics"}) {
		t.Errorf("ParseShares = %+v", got)
	}
	for _, text := range []string{"", "Some message the CLI prints", "docs  /a\nsomething else"} {
		if got := ParseShares(text); got != nil {
			t.Errorf("ParseShares(%q) = %+v, want nil", text, got)
		}
	}
}
