package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/AloysiousOrbegoso/camsweep/internal/wifi"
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

// The command is tested with a fake scanner: tests never touch the radio.
func TestWifiOutput(t *testing.T) {
	fake := func(context.Context) (wifi.Result, error) {
		return wifi.Result{Networks: []wifi.Network{{SSID: "Home"}}}, nil
	}
	for args, want := range map[string]string{"": `"Home"`, "--json": `"ssid": "Home"`} {
		cmd := newWifiCmd(fake)
		var out strings.Builder
		cmd.SetOut(&out)
		cmd.SetArgs(strings.Fields(args))
		if err := cmd.Execute(); err != nil {
			t.Fatalf("wifi %s: %v", args, err)
		}
		if !strings.Contains(out.String(), want) {
			t.Errorf("wifi %s: %q is missing from %s", args, want, out.String())
		}
	}
}

func TestWifiError(t *testing.T) {
	cmd := newWifiCmd(func(context.Context) (wifi.Result, error) { return wifi.Result{}, wifi.ErrRadioOff })
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs([]string{})
	if err := cmd.Execute(); !errors.Is(err, wifi.ErrRadioOff) {
		t.Errorf("got %v, want ErrRadioOff", err)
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
