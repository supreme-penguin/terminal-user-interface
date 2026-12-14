package tailscale

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

func TestParseAccounts(t *testing.T) {
	in := []byte(`[{"id":"dd88","nickname":"work","tailnet":"example.com","account":"alice@example.com","selected":true},
	{"id":"ab12","nickname":"home","tailnet":"home.example","account":"bob@example.com","selected":false}]`)
	a, err := ParseAccounts(in)
	if err != nil || len(a) != 2 || !a[0].Selected || a[1].ID != "ab12" {
		t.Fatalf("accounts=%+v err=%v", a, err)
	}
}

func TestSendFilesArgs(t *testing.T) {
	fake := &FakeRunner{Responses: map[string]Result{
		"file cp --update-interval=0 a.txt b.txt laptop:": {},
	}}
	if err := (&Client{Runner: fake}).SendFiles(context.Background(), []string{"a.txt", "b.txt"}, "laptop"); err != nil {
		t.Fatal(err)
	}
	want := []string{"file", "cp", "--update-interval=0", "a.txt", "b.txt", "laptop:"}
	if !reflect.DeepEqual(fake.Calls[0], want) {
		t.Fatalf("argv = %v", fake.Calls[0])
	}
	if err := (&Client{Runner: fake}).SendFiles(context.Background(), nil, "laptop"); err == nil {
		t.Fatal("no files should be an error")
	}
}

func TestReceiveFilesArgs(t *testing.T) {
	fake := &FakeRunner{Responses: map[string]Result{
		"file get --conflict=rename /tmp/in": {Stdout: []byte("got a.txt\n")},
	}}
	out, err := (&Client{Runner: fake}).ReceiveFiles(context.Background(), "/tmp/in", "rename")
	if err != nil || !strings.Contains(out, "got a.txt") {
		t.Fatalf("out=%q err=%v", out, err)
	}
}

func TestSwitchAndRemoveArgs(t *testing.T) {
	fake := &FakeRunner{Responses: map[string]Result{
		"switch ab12":        {},
		"switch remove ab12": {},
	}}
	c := &Client{Runner: fake}
	if err := c.SwitchAccount(context.Background(), "ab12"); err != nil {
		t.Fatal(err)
	}
	if err := c.RemoveAccount(context.Background(), "ab12"); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(fake.Calls[1], []string{"switch", "remove", "ab12"}) {
		t.Fatalf("remove argv = %v", fake.Calls[1])
	}
}
