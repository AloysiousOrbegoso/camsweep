package wifi

import (
	"net"
	"strconv"
	"strings"
)

// splitTerse splits a line of `nmcli -t` output, where colons and backslashes
// inside a value are escaped with a backslash.
func splitTerse(line string) []string {
	var fields []string
	var b strings.Builder
	for i := 0; i < len(line); i++ {
		switch c := line[i]; {
		case c == '\\' && i+1 < len(line):
			i++
			b.WriteByte(line[i])
		case c == ':':
			fields = append(fields, b.String())
			b.Reset()
		default:
			b.WriteByte(c)
		}
	}
	return append(fields, b.String())
}

// parseNmcli reads the columns IN-USE,SSID,BSSID,SIGNAL,CHAN,FREQ,SECURITY.
func parseNmcli(out string) []Network {
	var nets []Network
	for _, line := range strings.Split(out, "\n") {
		f := splitTerse(strings.TrimRight(line, "\r"))
		if len(f) != 7 {
			continue
		}
		mac, err := net.ParseMAC(f[2])
		if err != nil {
			continue
		}
		n := Network{
			Connected: f[0] == "*",
			SSID:      f[1],
			Hidden:    f[1] == "",
			BSSID:     mac.String(),
			Security:  f[6],
		}
		if pct, err := strconv.Atoi(f[3]); err == nil {
			n.SignalDBm, n.SignalEstimated = percentToDBm(pct), true
		}
		n.Channel, _ = strconv.Atoi(f[4])
		if mhz, err := strconv.Atoi(strings.TrimSuffix(f[5], " MHz")); err == nil {
			n.Band = bandFromMHz(mhz)
		}
		if n.Security == "" || n.Security == "--" {
			n.Security = Open
		}
		nets = append(nets, n)
	}
	return nets
}

// parseActiveSSID reads the columns ACTIVE,SSID and returns the name in use.
func parseActiveSSID(out string) string {
	for _, line := range strings.Split(out, "\n") {
		if f := splitTerse(strings.TrimRight(line, "\r")); len(f) == 2 && f[0] == "yes" {
			return f[1]
		}
	}
	return ""
}
