package arp

import (
	"context"
	"testing"
)

// TestReadLive reads this machine's real neighbor table through GetIpNetTable2
// and through Read, checking both work.
func TestReadLive(t *testing.T) {
	native, err := readIPNetTable2()
	if err != nil {
		t.Fatalf("GetIpNetTable2: %v", err)
	}
	for _, e := range filterUsable(native) {
		if !e.IP.Is4() || e.IfIndex == 0 {
			t.Errorf("bad entry %+v", e)
		}
	}
	if _, err := Read(context.Background()); err != nil {
		t.Fatalf("Read: %v", err)
	}
}
