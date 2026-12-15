package arp

import (
	"context"
	"net"
	"net/netip"
	"strings"
)

// Entry is one resolved IPv4 neighbor.
type Entry struct {
	IP      netip.Addr
	MAC     net.HardwareAddr
	IfName  string // interface name, when the source provides it
	IfIndex int    // interface index, when the source provides it (0 if unknown)
}

// Read returns the OS neighbor table: resolved IPv4 entries with a usable unicast
// MAC address. Incomplete, broadcast and multicast entries are dropped.
func Read(ctx context.Context) ([]Entry, error) {
	entries, err := readTable(ctx)
	if err != nil {
		return nil, err
	}
	return filterUsable(entries), nil
}

func filterUsable(entries []Entry) []Entry {
	out := entries[:0]
	for _, e := range entries {
		if e.IP.Is4() && UsableMAC(e.MAC) {
			out = append(out, e)
		}
	}
	return out
}

// UsableMAC reports whether mac is a 6-byte unicast address that is not all zeros.
// Broadcast (ff:ff:...) and multicast addresses have the low bit of the first octet set.
func UsableMAC(mac net.HardwareAddr) bool {
	if len(mac) != 6 || mac[0]&0x01 != 0 {
		return false
	}
	for _, b := range mac {
		if b != 0 {
			return true
		}
	}
	return false
}

// parseMAC accepts "aa:bb:cc:dd:ee:ff", "aa-bb-cc-dd-ee-ff" and macOS's short form
// "0:1b:2:dd:e:ff" (leading zeros dropped).
func parseMAC(s string) (net.HardwareAddr, bool) {
	s = strings.ReplaceAll(s, "-", ":")
	parts := strings.Split(s, ":")
	if len(parts) != 6 {
		return nil, false
	}
	mac := make(net.HardwareAddr, 6)
	for i, p := range parts {
		if len(p) == 0 || len(p) > 2 {
			return nil, false
		}
		var v byte
		for _, c := range []byte(p) {
			var d byte
			switch {
			case c >= '0' && c <= '9':
				d = c - '0'
			case c >= 'a' && c <= 'f':
				d = c - 'a' + 10
			case c >= 'A' && c <= 'F':
				d = c - 'A' + 10
			default:
				return nil, false
			}
			v = v<<4 | d
		}
		mac[i] = v
	}
	return mac, true
}
