package wifi

import (
	"errors"
	"math"
	"strings"
	"unicode"
)

// Security of a network with no password, the one value the flag rules read.
const Open = "Open"

// Bands.
const (
	Band24 = "2.4 GHz"
	Band5  = "5 GHz"
	Band6  = "6 GHz"
)

// Network is one access point seen nearby.
type Network struct {
	SSID   string `json:"ssid"`
	Hidden bool   `json:"hidden"` // broadcasts no name
	BSSID  string `json:"bssid,omitempty"`
	// SignalDBm is 0 when unknown. SignalEstimated marks values converted from
	// the percentage some systems report instead.
	SignalDBm       int    `json:"signalDbm,omitempty"`
	SignalEstimated bool   `json:"signalEstimated,omitempty"`
	Channel         int    `json:"channel,omitempty"`
	Band            string `json:"band,omitempty"`
	Security        string `json:"security,omitempty"` // empty if unknown
	Connected       bool   `json:"connected"`          // this computer is using it
	Vendor          string `json:"vendor,omitempty"`
	Flags           []Flag `json:"flags"`
}

// Flag is one reason to look closer at a network.
type Flag struct {
	Code   string `json:"code"`
	Reason string `json:"reason"`
}

// Raw is what an OS scanner saw, before any rules run.
type Raw struct {
	Networks []Network
	// NamesWithheld means the system hid network names and addresses, usually
	// because location access is off.
	NamesWithheld bool
}

// Errors an OS scanner returns when it cannot look at all.
var (
	ErrNoAdapter  = errors.New("no Wi-Fi adapter found")
	ErrRadioOff   = errors.New("Wi-Fi is turned off")
	ErrPermission = errors.New("the system refused to list Wi-Fi networks: turn on location access for this app (Windows: Settings > Privacy & security > Location)")
)

// percentToDBm converts a 0-100 signal quality using the linear scale Windows
// documents (0 = -100 dBm, 100 = -50 dBm). NetworkManager uses its own scale, so
// the result is an estimate everywhere.
func percentToDBm(p int) int {
	return int(math.Round(float64(min(max(p, 0), 100))/2)) - 100
}

// bandFromMHz names the band of a channel center frequency.
func bandFromMHz(mhz int) string {
	switch {
	case mhz >= 2400 && mhz < 2500:
		return Band24
	case mhz >= 4900 && mhz < 5925:
		return Band5
	case mhz >= 5925 && mhz <= 7125:
		return Band6
	}
	return ""
}

// channelFromMHz returns the channel number for a center frequency, or 0.
func channelFromMHz(mhz int) int {
	switch {
	case mhz == 2484:
		return 14
	case mhz >= 2412 && mhz <= 2472:
		return (mhz - 2407) / 5
	case mhz == 5935:
		return 2
	case mhz > 5950 && mhz <= 7115:
		return (mhz - 5950) / 5
	case mhz >= 5000 && mhz < 5925:
		return (mhz - 5000) / 5
	}
	return 0
}

// cleanSSID makes a name safe to print. Anyone nearby chooses these bytes, so
// control and formatting characters (terminal escapes, text-direction
// overrides) are replaced.
func cleanSSID(s string) string {
	s = strings.ToValidUTF8(strings.TrimRight(s, "\x00"), "�")
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return '�'
		}
		return r
	}, s)
}
