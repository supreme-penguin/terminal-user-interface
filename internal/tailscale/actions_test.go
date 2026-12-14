package tailscale

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestSetArgs(t *testing.T) {
	got := SetArgs([]Change{{"ssh", "true"}, {"hostname", "box"}}, "")
	want := []string{"set", "--ssh=true", "--hostname=box"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	got = SetArgs([]Change{{"ssh", "true"}}, "lose-ssh")
	if got[len(got)-1] != "--accept-risk=lose-ssh" {
		t.Fatalf("risk flag missing: %v", got)
	}
}

func TestSetEmptyIsError(t *testing.T) {
	if err := (&Client{Runner: &FakeRunner{}}).Set(context.Background(), nil, ""); err == nil {
		t.Fatal("empty change set should be an error, not a CLI call")
	}
}

func TestSetRiskPromptIsClassified(t *testing.T) {
	fake := &FakeRunner{Responses: map[string]Result{
		"set --ssh=false": {ExitCode: 1, Stderr: []byte("this would disconnect SSH; use --accept-risk=lose-ssh")},
	}}
	err := (&Client{Runner: fake}).Set(context.Background(), []Change{{"ssh", "false"}}, "")
	var te *Error
	if !errors.As(err, &te) || te.Kind != KindRiskPrompt {
		t.Fatalf("want risk prompt, got %v", err)
	}
}

func TestSetWithAcceptRiskCallsCLI(t *testing.T) {
	fake := &FakeRunner{Responses: map[string]Result{
		"set --ssh=false --accept-risk=lose-ssh": {},
	}}
	if err := (&Client{Runner: fake}).Set(context.Background(), []Change{{"ssh", "false"}}, "lose-ssh"); err != nil {
		t.Fatal(err)
	}
}
