package arp

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
)

func readTable(ctx context.Context) ([]Entry, error) {
	f, err := os.Open("/proc/net/arp")
	if err == nil {
		defer f.Close()
		return ParseProcNetARP(f)
	}
	out, cmdErr := exec.CommandContext(ctx, "ip", "-4", "neigh", "show").Output()
	if cmdErr != nil {
		return nil, fmt.Errorf("reading neighbor table: /proc/net/arp: %v; ip neigh: %w", err, cmdErr)
	}
	return ParseIPNeigh(bytes.NewReader(out))
}
