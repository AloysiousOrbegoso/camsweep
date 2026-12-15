package report

import (
	"strings"
	"time"

	"github.com/AloysiousOrbegoso/camsweep/internal/score"
	"github.com/AloysiousOrbegoso/camsweep/internal/wifi"
)

// View is a scan result worded for a screen or a page. The app and the HTML
// report both show it, so they cannot drift apart. A nil part did not run.
type View struct {
	Network *NetworkView `json:"network"`
	Wifi    *WifiView    `json:"wifi"`
}

// NetworkView is the network scan.
type NetworkView struct {
	When      string       `json:"when"`
	At        string       `json:"at"` // When in RFC 3339, for the app to format
	Interface string       `json:"interface"`
	Address   string       `json:"address"`
	Ranges    string       `json:"ranges"`
	Addresses int          `json:"addresses"`
	Notice    string       `json:"notice"` // set when the scan probably could not see much
	Summary   []string     `json:"summary"`
	Flagged   int          `json:"flagged"` // devices worth checking or likely cameras
	Devices   []DeviceView `json:"devices"`
	Notes     []string     `json:"notes"`
}

// DeviceView is one device. This computer has no score.
type DeviceView struct {
	Title   string         `json:"title"` // address, hardware address and what it is
	IP      string         `json:"ip"`
	Name    string         `json:"name"`
	Role    string         `json:"role"`
	Band    string         `json:"band"`
	Score   int            `json:"score"`
	Reasons []score.Reason `json:"reasons"`
	Facts   []Fact         `json:"facts"`

	MAC        string `json:"mac"`
	Vendor     string `json:"vendor"` // the brand if known, else the registered maker
	Randomized bool   `json:"randomized"`
}

// WifiView is the list of nearby networks.
type WifiView struct {
	When     string   `json:"when"`
	Notices  []string `json:"notices"`
	Summary  string   `json:"summary"`
	Flagged  int      `json:"flagged"`
	Networks []APView `json:"networks"`
}

// APView is one nearby access point.
type APView struct {
	Name  string   `json:"name"`
	Facts string   `json:"facts"`
	Flags []string `json:"flags"`

	Label           string `json:"label"` // Name without the note about the network in use
	BSSID           string `json:"bssid"`
	Vendor          string `json:"vendor"`
	SignalDBm       int    `json:"signalDbm"` // 0 = unknown
	SignalEstimated bool   `json:"signalEstimated"`
	Channel         int    `json:"channel"`
	Band            string `json:"band"`
	Security        string `json:"security"` // empty = unknown
	Connected       bool   `json:"connected"`
}

// NewView words a network scan, a Wi-Fi scan or both; either may be nil. Its
// lists are never nil, so they are arrays in JSON.
func NewView(r *Result, nearby *wifi.Result) View {
	var v View
	if r != nil {
		var summary strings.Builder
		writeSummary(&summary, r.Devices)
		n := &NetworkView{
			When:      r.StartedAt.Local().Format(time.RFC1123), // the JSON result keeps UTC
			At:        r.StartedAt.Format(time.RFC3339),
			Interface: r.Network.Interface,
			Address:   r.Network.Address,
			Ranges:    strings.Join(r.Scanned, ", "),
			Addresses: r.Addresses,
			Notice:    r.Coverage.Notice,
			Summary:   strings.Split(strings.TrimRight(summary.String(), "\n"), "\n"),
			Devices:   []DeviceView{},
			Notes:     append([]string{}, r.Notes...),
		}
		for _, d := range r.Devices {
			item := DeviceView{
				Title:   strings.Join(identity(d), " · "),
				IP:      d.IP,
				Name:    deviceName(d),
				Role:    d.Role,
				Reasons: []score.Reason{},
				Facts:   []Fact{},

				MAC:        d.MAC,
				Vendor:     d.VendorBrand,
				Randomized: d.RandomizedMAC,
			}
			if item.Vendor == "" {
				item.Vendor = d.Vendor
			}
			if d.Role != RoleSelf {
				if d.Verdict != nil {
					item.Band, item.Score = d.Verdict.Band, d.Verdict.Score
					item.Reasons = append(item.Reasons, d.Verdict.Reasons...)
					if item.Band == score.BandLikely || item.Band == score.BandWorth {
						n.Flagged++
					}
				}
				item.Facts = append(item.Facts, facts(d)...)
			}
			n.Devices = append(n.Devices, item)
		}
		v.Network = n
	}
	if nearby != nil {
		w := &WifiView{
			When:     nearby.ScannedAt.Format(time.RFC1123),
			Notices:  append([]string{}, nearby.Notices...),
			Summary:  wifiSummary(nearby.Networks),
			Networks: []APView{},
		}
		for _, n := range nearby.Networks {
			item := APView{
				Name:  networkName(n),
				Facts: strings.Join(networkFacts(n), ", "),
				Flags: []string{},

				Label:           networkLabel(n),
				BSSID:           n.BSSID,
				Vendor:          n.Vendor,
				SignalDBm:       n.SignalDBm,
				SignalEstimated: n.SignalEstimated,
				Channel:         n.Channel,
				Band:            n.Band,
				Security:        n.Security,
				Connected:       n.Connected,
			}
			for _, f := range n.Flags {
				item.Flags = append(item.Flags, f.Reason)
			}
			if len(item.Flags) > 0 {
				w.Flagged++
			}
			w.Networks = append(w.Networks, item)
		}
		v.Wifi = w
	}
	return v
}

// deviceName is the best short name for a device in a list.
func deviceName(d Device) string {
	switch {
	case d.Role != "":
		return d.Role
	case d.UPnP != nil && len(d.UPnP.Devices) > 0 && d.UPnP.Devices[0].FriendlyName != "":
		return d.UPnP.Devices[0].FriendlyName
	case len(d.Hostnames) > 0:
		return d.Hostnames[0]
	case d.VendorBrand != "":
		return d.VendorBrand
	case d.Vendor != "":
		return d.Vendor
	case d.RandomizedMAC:
		return "private address (usually a phone or laptop)"
	default:
		return "unknown device"
	}
}
