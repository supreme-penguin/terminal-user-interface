package tailscale

import (
	"reflect"
	"testing"
)

func TestSSHAndNCCommands(t *testing.T) {
	c, err := SSHCommand("server")
	if err != nil || !reflect.DeepEqual(c.Args, []string{DefaultBinary, "ssh", "server"}) {
		t.Fatalf("ssh args = %v, err %v", c.Args, err)
	}
	n, err := NCCommand("server", "8080")
	if err != nil || !reflect.DeepEqual(n.Args, []string{DefaultBinary, "nc", "server", "8080"}) {
		t.Fatalf("nc args = %v, err %v", n.Args, err)
	}
}

// Targets are passed to exec without a shell, so shell metacharacters are
// literal. The dangers that remain are empty values, embedded spaces, and a
// leading dash, which the CLI would read as a flag.
func TestUnsafeTargetsRefused(t *testing.T) {
	for _, bad := range []string{"", "   ", "-oProxyCommand=x", "a b"} {
		if _, err := SSHCommand(bad); err == nil {
			t.Errorf("SSHCommand(%q) should be refused", bad)
		}
	}
}

func TestPortValidation(t *testing.T) {
	for _, ok := range []string{"1", "22", "65535"} {
		if !ValidPort(ok) {
			t.Errorf("%q should be valid", ok)
		}
	}
	for _, bad := range []string{"", "0", "65536", "-1", "http", "22; ls"} {
		if ValidPort(bad) {
			t.Errorf("%q should be invalid", bad)
		}
	}
	if _, err := NCCommand("server", "http"); err == nil {
		t.Fatal("non-numeric port must be refused")
	}
}
