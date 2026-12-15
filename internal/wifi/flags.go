package wifi

import (
	"cmp"
	"fmt"
	"net"
	"regexp"
	"slices"

	"go.yaml.in/yaml/v3"

	"github.com/AloysiousOrbegoso/camsweep/data"
	"github.com/AloysiousOrbegoso/camsweep/internal/oui"
)

// Flag codes.
const (
	FlagName       = "camera-name"
	FlagVendor     = "camera-vendor"
	FlagOpen       = "strong-open"
	FlagHidden     = "strong-hidden"
	FlagSameRouter = "same-router"
)

// Signal levels in dBm; closer to zero is stronger.
const (
	veryStrong = -50 // probably in the same room or the next one
	strong     = -65
)

type namePattern struct {
	label string
	re    *regexp.Regexp
}

// Analyzer applies the flag rules.
type Analyzer struct {
	db       *oui.DB
	patterns []namePattern
}

// NewAnalyzer loads the embedded name patterns. db is used for vendor lookup.
func NewAnalyzer(db *oui.DB) (*Analyzer, error) {
	b, err := data.FS.ReadFile("camera_ssid_patterns.yaml")
	if err != nil {
		return nil, fmt.Errorf("opening embedded camera_ssid_patterns.yaml: %w", err)
	}
	var doc struct {
		Patterns []struct {
			Label  string `yaml:"label"`
			Regex  string `yaml:"regex"`
			Source string `yaml:"source"`
		} `yaml:"patterns"`
	}
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("parsing camera_ssid_patterns.yaml: %w", err)
	}
	a := &Analyzer{db: db}
	for _, p := range doc.Patterns {
		if p.Label == "" || p.Source == "" {
			return nil, fmt.Errorf("camera_ssid_patterns.yaml: %q needs a label and a source", p.Regex)
		}
		re, err := regexp.Compile("(?i)" + p.Regex)
		if err != nil {
			return nil, fmt.Errorf("camera_ssid_patterns.yaml: %w", err)
		}
		a.patterns = append(a.patterns, namePattern{label: p.Label, re: re})
	}
	return a, nil
}

// Analyze cleans names, fills in vendors and flags, and returns the networks
// with flagged ones first, then by signal.
func (a *Analyzer) Analyze(in []Network) []Network {
	out := slices.Clone(in)
	var current []Network
	for i := range out {
		out[i].SSID = cleanSSID(out[i].SSID)
		out[i].Flags = []Flag{}
		if out[i].Connected {
			current = append(current, out[i])
		}
	}
	for i := range out {
		a.flag(&out[i], current)
	}
	slices.SortStableFunc(out, func(x, y Network) int {
		if c := cmp.Compare(min(len(y.Flags), 1), min(len(x.Flags), 1)); c != 0 {
			return c
		}
		return cmp.Compare(rank(y), rank(x))
	})
	return out
}

// rank orders by signal, with unknown last.
func rank(n Network) int {
	if n.SignalDBm == 0 {
		return -1000
	}
	return n.SignalDBm
}

func (a *Analyzer) flag(n *Network, current []Network) {
	add := func(code, format string, args ...any) {
		n.Flags = append(n.Flags, Flag{Code: code, Reason: fmt.Sprintf(format, args...)})
	}
	mac, err := net.ParseMAC(n.BSSID)
	if err == nil && len(mac) == 6 {
		v := a.db.Lookup(mac)
		if n.Vendor = cmp.Or(v.Brand, v.Org); v.Category == oui.Strong {
			add(FlagVendor, "Its radio is made by %s, which makes cameras or video recorders.", v.Brand)
		}
	}
	// A network this computer chose to join is not reported for its name or
	// signal.
	if n.Connected {
		return
	}
	for _, p := range a.patterns {
		if p.re.MatchString(n.SSID) {
			add(FlagName, "Its name looks like one used by a %s.", p.label)
			break
		}
	}
	// Estimated values top out at -50, so there "very strong" includes it.
	near := n.SignalDBm != 0 && (n.SignalDBm > veryStrong || n.SignalEstimated && n.SignalDBm == veryStrong)
	ownName := n.SSID != "" && slices.ContainsFunc(current, func(c Network) bool { return c.SSID == n.SSID })
	if near && n.Security == Open && !ownName {
		add(FlagOpen, "It has no password, its signal is very strong (it is probably close by) and it is not the network you are on.")
	}
	if near && n.Hidden {
		add(FlagHidden, "It hides its name and its signal is very strong, so it is probably close by.")
	}
	if n.SignalDBm != 0 && n.SignalDBm >= strong && !ownName &&
		slices.ContainsFunc(current, func(c Network) bool { return sameRouter(c.BSSID, n.BSSID) }) {
		add(FlagSameRouter, "It seems to come from the same router as your network. That is often just a guest or 5 GHz network, but devices on it would not show up in a scan of yours.")
	}
}

// sameRouter reports whether two addresses differ only in the last octet or in
// the locally-administered bit, as one access point's extra networks usually do.
func sameRouter(a, b string) bool {
	x, errX := net.ParseMAC(a)
	y, errY := net.ParseMAC(b)
	if errX != nil || errY != nil || len(x) != 6 || len(y) != 6 {
		return false
	}
	x[0] &^= 0x02
	y[0] &^= 0x02
	return slices.Equal(x[:5], y[:5])
}
