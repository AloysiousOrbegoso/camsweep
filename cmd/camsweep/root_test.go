package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	cmd := newRootCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func TestVersion(t *testing.T) {
	out, err := run(t, "version")
	if err != nil {
		t.Fatalf("version: %v", err)
	}
	if want := "camsweep " + version; !strings.Contains(out, want) {
		t.Errorf("output %q does not contain %q", out, want)
	}
}

func TestScanFlags(t *testing.T) {
	out, err := run(t, "scan", "--help")
	if err != nil {
		t.Fatalf("scan --help: %v", err)
	}
	for _, flag := range []string{"--iface", "--cidr", "--timeout", "--json", "--verbose", "--reverse-dns"} {
		if !strings.Contains(out, flag) {
			t.Errorf("scan help is missing %s", flag)
		}
	}
}

func TestWifiFlags(t *testing.T) {
	out, err := run(t, "wifi", "--help")
	if err != nil {
		t.Fatalf("wifi --help: %v", err)
	}
	if !strings.Contains(out, "--json") {
		t.Error("wifi help is missing --json")
	}
}

func TestWifiNotImplemented(t *testing.T) {
	if _, err := run(t, "wifi"); !errors.Is(err, errNotImplemented) {
		t.Errorf("wifi: got %v, want errNotImplemented", err)
	}
}

func TestScanRejectsBadTimeout(t *testing.T) {
	if _, err := run(t, "scan", "--timeout", "0s"); err == nil || !strings.Contains(err.Error(), "--timeout") {
		t.Errorf("got %v, want a --timeout error", err)
	}
}

func TestUnknownCommand(t *testing.T) {
	if _, err := run(t, "nope"); err == nil {
		t.Error("unknown command: expected an error")
	}
}

// Reverse DNS can leave the local network, so it must stay opt-in.
func TestReverseDNSOffByDefault(t *testing.T) {
	cmd, _, err := newRootCmd().Find([]string{"scan"})
	if err != nil {
		t.Fatalf("find scan: %v", err)
	}
	flag := cmd.Flags().Lookup("reverse-dns")
	if flag == nil || flag.DefValue != "false" {
		t.Fatalf("--reverse-dns must exist and default to false, got %+v", flag)
	}
}
