package wifi

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
)

// nmcliFields is the column order parseNmcli expects.
const nmcliFields = "IN-USE,SSID,BSSID,SIGNAL,CHAN,FREQ,SECURITY"

// scanOS asks NetworkManager, or iw when running as root without it.
// TODO(verify on linux): the parsers are tested, but neither path has been run
// on real hardware.
func scanOS(ctx context.Context) (Raw, error) {
	nets, err := scanNmcli(ctx)
	if err == nil || errors.Is(err, ErrNoAdapter) || errors.Is(err, ErrRadioOff) || ctx.Err() != nil {
		return Raw{Networks: nets}, err
	}
	if os.Geteuid() != 0 {
		return Raw{}, fmt.Errorf("%w (without NetworkManager, scanning needs root and the iw tool)", err)
	}
	nets, iwErr := scanIw(ctx)
	if iwErr != nil {
		return Raw{}, fmt.Errorf("%w; iw fallback: %w", err, iwErr)
	}
	return Raw{Networks: nets}, nil
}

func run(ctx context.Context, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C.UTF-8")
	b, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && len(exit.Stderr) > 0 {
			err = fmt.Errorf("%w: %s", err, strings.TrimSpace(string(exit.Stderr)))
		}
		return "", fmt.Errorf("%s: %w", name, err)
	}
	return string(b), nil
}

func scanNmcli(ctx context.Context) ([]Network, error) {
	list := func(rescan string) (string, error) {
		return run(ctx, "nmcli", "-t", "-f", nmcliFields, "device", "wifi", "list", "--rescan", rescan)
	}
	out, err := list("yes")
	if err != nil {
		// A fresh scan can be refused, for instance right after another one.
		out, err = list("auto")
	}
	if err != nil {
		return nil, err
	}
	if nets := parseNmcli(out); len(nets) > 0 {
		return nets, nil
	}
	if types, err := run(ctx, "nmcli", "-t", "-f", "TYPE", "device"); err == nil &&
		!slices.Contains(strings.Fields(types), "wifi") {
		return nil, ErrNoAdapter
	}
	if state, err := run(ctx, "nmcli", "radio", "wifi"); err == nil && strings.TrimSpace(state) == "disabled" {
		return nil, ErrRadioOff
	}
	return nil, nil
}

func scanIw(ctx context.Context) ([]Network, error) {
	out, err := run(ctx, "iw", "dev")
	if err != nil {
		return nil, err
	}
	names := parseIwInterfaces(out)
	if len(names) == 0 {
		return nil, ErrNoAdapter
	}
	var nets []Network
	var failed error
	ok := false
	for _, name := range names {
		out, err := run(ctx, "iw", "dev", name, "scan")
		if err != nil {
			failed = err
			continue
		}
		ok = true
		nets = append(nets, parseIwScan(out)...)
	}
	if !ok {
		return nil, failed
	}
	return nets, nil
}
