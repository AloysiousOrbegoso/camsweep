package wifi

import (
	"net"
	"regexp"
	"strconv"
	"strings"
)

// netsh labels are translated on non-English Windows, but "SSID", "BSSID", the
// order of the lines and the units are not.
var (
	netshSSID  = regexp.MustCompile(`^SSID \d+\s*:(.*)$`)
	netshBSSID = regexp.MustCompile(`^\s+BSSID \d+\s*:\s*([0-9a-fA-F:]{17})\s*$`)
)

// parseNetsh reads `netsh wlan show networks mode=bssid`.
func parseNetsh(out string) []Network {
	var nets []Network
	var ssid, security string
	var attrs []string // values under the current SSID, before its first BSSID
	cur := -1
	channelSeen := false
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if m := netshSSID.FindStringSubmatch(line); m != nil {
			ssid, security, attrs, cur = strings.TrimSpace(m[1]), "", nil, -1
			continue
		}
		if m := netshBSSID.FindStringSubmatch(line); m != nil {
			security = netshSecurity(attrs)
			nets = append(nets, Network{
				SSID: ssid, Hidden: ssid == "", BSSID: strings.ToLower(m[1]), Security: security,
			})
			cur, channelSeen = len(nets)-1, false
			continue
		}
		_, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		if cur < 0 {
			attrs = append(attrs, value)
			continue
		}
		n := &nets[cur]
		if p, found := strings.CutSuffix(value, "%"); found && n.SignalDBm == 0 {
			if pct, err := strconv.Atoi(strings.TrimSpace(p)); err == nil {
				n.SignalDBm, n.SignalEstimated = percentToDBm(pct), true
			}
		} else if strings.HasSuffix(value, "GHz") {
			n.Band = strings.Replace(value, ",", ".", 1)
		} else if ch, err := strconv.Atoi(value); err == nil && n.SignalDBm != 0 && !channelSeen {
			// The first bare number after the signal is the channel; later
			// ones describe the access point's load.
			n.Channel, channelSeen = ch, true
		}
	}
	return nets
}

// netshSecurity reads the network type, authentication and encryption values.
// Only the English word for an open network is recognised; an unrecognised one
// is left unknown, not guessed.
func netshSecurity(attrs []string) string {
	if len(attrs) < 3 {
		return ""
	}
	auth, cipher := attrs[1], attrs[2]
	switch {
	case cipher == "WEP":
		return "WEP"
	case auth == "Open":
		return Open
	case strings.HasPrefix(auth, "WPA"):
		return auth
	}
	return ""
}

// parseNetshInterfaces returns the addresses of the access points in use, from
// `netsh wlan show interfaces`.
func parseNetshInterfaces(out string) []string {
	var bssids []string
	for _, line := range strings.Split(out, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok || !strings.Contains(key, "BSSID") {
			continue
		}
		if mac, err := net.ParseMAC(strings.TrimSpace(value)); err == nil {
			bssids = append(bssids, mac.String())
		}
	}
	return bssids
}
