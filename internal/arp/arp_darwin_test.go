package arp

import (
	"context"
	"testing"
)

// TestRIBMatchesArpCommand checks the sysctl reader against `arp -an` on a real
// Mac (the CI runner): if arp -an sees neighbors, the RIB reader must too.
func TestRIBMatchesArpCommand(t *testing.T) {
	cmd, err := readArpCommand(context.Background())
	if err != nil {
		t.Skipf("arp -an unavailable: %v", err)
	}
	rib, err := readRIB()
	if err != nil {
		t.Fatalf("readRIB: %v", err)
	}
	cmdUsable, ribUsable := filterUsable(cmd), filterUsable(rib)
	if len(cmdUsable) == 0 {
		t.Skip("neighbor table is empty on this machine")
	}
	if len(ribUsable) == 0 {
		t.Fatalf("arp -an lists %d neighbors but the sysctl reader found none", len(cmdUsable))
	}
	inRIB := make(map[string]bool)
	for _, e := range ribUsable {
		inRIB[e.IP.String()+"="+e.MAC.String()] = true
	}
	for _, e := range cmdUsable {
		if !inRIB[e.IP.String()+"="+e.MAC.String()] {
			t.Logf("in arp -an but not in sysctl result: %s (tables can change between reads)", e.IP)
		}
	}
}
