package arp

import (
	"bufio"
	"io"
	"net/netip"
	"strconv"
	"strings"
)

// These parsers are built on every OS so their tests run everywhere.

// ParseProcNetARP parses Linux's /proc/net/arp:
//
//	IP address       HW type     Flags       HW address            Mask     Device
//	192.168.1.1      0x1         0x2         aa:bb:cc:dd:ee:ff     *        wlan0
//
// Rows with flags 0x0 are incomplete (no reply yet) and are skipped.
func ParseProcNetARP(r io.Reader) ([]Entry, error) {
	var out []Entry
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 6 {
			continue
		}
		ip, err := netip.ParseAddr(f[0])
		if err != nil {
			continue // header
		}
		flags, err := strconv.ParseUint(strings.TrimPrefix(f[2], "0x"), 16, 32)
		if err != nil || flags == 0 {
			continue
		}
		mac, ok := parseMAC(f[3])
		if !ok {
			continue
		}
		out = append(out, Entry{IP: ip, MAC: mac, IfName: f[5]})
	}
	return out, sc.Err()
}

// ParseIPNeigh parses `ip -4 neigh show`:
//
//	192.168.1.1 dev wlan0 lladdr aa:bb:cc:dd:ee:ff REACHABLE
//	192.168.1.9 dev wlan0 FAILED
func ParseIPNeigh(r io.Reader) ([]Entry, error) {
	var out []Entry
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 0 {
			continue
		}
		ip, err := netip.ParseAddr(f[0])
		if err != nil {
			continue
		}
		e := Entry{IP: ip}
		ok := false
		for i := 1; i+1 < len(f); i++ {
			switch f[i] {
			case "dev":
				e.IfName = f[i+1]
			case "lladdr":
				e.MAC, ok = parseMAC(f[i+1])
			}
		}
		state := f[len(f)-1]
		if !ok || state == "FAILED" || state == "INCOMPLETE" {
			continue
		}
		out = append(out, e)
	}
	return out, sc.Err()
}

// ParseBSDArp parses macOS/BSD `arp -an`:
//
//	? (192.168.1.1) at 0:11:22:33:44:55 on en0 ifscope [ethernet]
//	? (192.168.1.9) at (incomplete) on en0 ifscope [ethernet]
func ParseBSDArp(r io.Reader) ([]Entry, error) {
	var out []Entry
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 4 || f[2] != "at" {
			continue
		}
		ip, err := netip.ParseAddr(strings.Trim(f[1], "()"))
		if err != nil {
			continue
		}
		mac, ok := parseMAC(f[3])
		if !ok {
			continue // "(incomplete)"
		}
		e := Entry{IP: ip, MAC: mac}
		for i := 4; i+1 < len(f); i++ {
			if f[i] == "on" {
				e.IfName = f[i+1]
				break
			}
		}
		out = append(out, e)
	}
	return out, sc.Err()
}

// ParseWindowsArp parses Windows `arp -a`. The labels are localized, so lines are
// recognised by shape, not by words:
//
//	Interface: 192.168.1.20 --- 0xb          (section header: our IP, "---", hex index)
//	  192.168.1.1           aa-bb-cc-dd-ee-ff     dynamic
func ParseWindowsArp(r io.Reader) ([]Entry, error) {
	var out []Entry
	ifIndex := 0
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) >= 4 && f[len(f)-2] == "---" {
			if idx, err := strconv.ParseUint(strings.TrimPrefix(strings.ToLower(f[len(f)-1]), "0x"), 16, 32); err == nil {
				ifIndex = int(idx)
			}
			continue
		}
		if len(f) < 2 {
			continue
		}
		ip, err := netip.ParseAddr(f[0])
		if err != nil {
			continue
		}
		mac, ok := parseMAC(f[1])
		if !ok {
			continue
		}
		out = append(out, Entry{IP: ip, MAC: mac, IfIndex: ifIndex})
	}
	return out, sc.Err()
}
