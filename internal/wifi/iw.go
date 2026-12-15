package wifi

import (
	"net"
	"strconv"
	"strings"
)

// parseIwInterfaces returns the interface names from `iw dev`.
func parseIwInterfaces(out string) []string {
	var names []string
	for _, line := range strings.Split(out, "\n") {
		if name, ok := strings.CutPrefix(strings.TrimSpace(line), "Interface "); ok {
			names = append(names, name)
		}
	}
	return names
}

// parseIwScan reads `iw dev <if> scan`. Its format is not meant to be stable, so
// only lines at the first indent level and the start of each block are used.
func parseIwScan(out string) []Network {
	var nets []Network
	var privacy, wpa, rsn, sae bool
	finish := func() {
		if len(nets) == 0 {
			return
		}
		n := &nets[len(nets)-1]
		switch {
		case sae:
			n.Security = "WPA3-Personal"
		case rsn:
			n.Security = "WPA2"
		case wpa:
			n.Security = "WPA"
		case privacy:
			n.Security = "WEP"
		default:
			n.Security = Open
		}
	}
	inBlock := false
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if rest, ok := strings.CutPrefix(line, "BSS "); ok {
			finish()
			privacy, wpa, rsn, sae = false, false, false, false
			addr, tail, _ := strings.Cut(rest, "(")
			mac, err := net.ParseMAC(strings.TrimSpace(addr))
			if inBlock = err == nil; inBlock {
				nets = append(nets, Network{
					BSSID: mac.String(), Hidden: true,
					Connected: strings.HasSuffix(strings.TrimSpace(tail), "-- associated"),
				})
			}
			continue
		}
		if !inBlock {
			continue
		}
		if strings.Contains(line, "Authentication suites:") && strings.Contains(line, "SAE") {
			sae = true
		}
		field, ok := strings.CutPrefix(line, "\t")
		if !ok || strings.HasPrefix(field, "\t") || strings.HasPrefix(field, " ") {
			continue
		}
		key, value, _ := strings.Cut(field, ":")
		value = strings.TrimSpace(value)
		n := &nets[len(nets)-1]
		switch key {
		case "freq":
			if f, err := strconv.ParseFloat(value, 64); err == nil {
				n.Channel, n.Band = channelFromMHz(int(f)), bandFromMHz(int(f))
			}
		case "signal":
			if f, err := strconv.ParseFloat(strings.TrimSuffix(value, " dBm"), 64); err == nil {
				n.SignalDBm = int(f)
			}
		case "SSID":
			n.SSID = strings.TrimRight(unescapeIw(value), "\x00")
			n.Hidden = n.SSID == ""
		case "capability":
			privacy = strings.Contains(value, "Privacy")
		case "RSN":
			rsn = true
		case "WPA":
			wpa = true
		}
	}
	finish()
	return nets
}

// unescapeIw turns iw's \xNN escapes back into bytes.
func unescapeIw(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) && s[i+1] == 'x' {
			if v, err := strconv.ParseUint(s[i+2:i+4], 16, 8); err == nil {
				b.WriteByte(byte(v))
				i += 3
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
