package wifi

import (
	"encoding/binary"
	"testing"
)

func TestConnectionSSID(t *testing.T) {
	b := make([]byte, 600)
	binary.LittleEndian.PutUint32(b, 1)
	binary.LittleEndian.PutUint32(b[520:], 4)
	copy(b[524:], "home-extra")
	if got := connectionSSID(b); got != "home" {
		t.Errorf("connected: got %q", got)
	}
	binary.LittleEndian.PutUint32(b[520:], 33)
	if got := connectionSSID(b); got != "" {
		t.Errorf("bad length: got %q", got)
	}
	binary.LittleEndian.PutUint32(b, 0)
	binary.LittleEndian.PutUint32(b[520:], 4)
	if got := connectionSSID(b); got != "" {
		t.Errorf("not connected: got %q", got)
	}
	if got := connectionSSID(b[:100]); got != "" {
		t.Errorf("short: got %q", got)
	}
}

func TestParseActiveSSID(t *testing.T) {
	if got := parseActiveSSID("no:Other\nyes:My\\:Place\n"); got != "My:Place" {
		t.Errorf("got %q", got)
	}
	if got := parseActiveSSID("no:Other\n"); got != "" {
		t.Errorf("got %q", got)
	}
}
