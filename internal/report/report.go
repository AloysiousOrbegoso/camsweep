package report

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/AloysiousOrbegoso/camsweep/internal/discover"
	"github.com/AloysiousOrbegoso/camsweep/internal/probe"
	"github.com/AloysiousOrbegoso/camsweep/internal/scan"
	"github.com/AloysiousOrbegoso/camsweep/internal/score"
	"github.com/AloysiousOrbegoso/camsweep/internal/wifi"
)

// Role labels for devices whose identity is known for sure.
const (
	RoleRouter = "router"
	RoleSelf   = "this computer"
)

// Result is the outcome of `camsweep scan`.
type Result struct {
	Version   string    `json:"version"`
	StartedAt time.Time `json:"started_at"`
	Duration  float64   `json:"duration_seconds"`
	Network   Network   `json:"network"`
	Scanned   []string  `json:"scanned_ranges"`
	Addresses int       `json:"addresses_scanned"`
	Coverage  Coverage  `json:"coverage"`
	Devices   []Device  `json:"devices"` // most camera-like first, this computer last
	Notes     []string  `json:"notes,omitempty"`
}

// Coverage says how much of the network the scan could see.
type Coverage struct {
	// IsolationSuspected is set when nothing but the router and this computer
	// showed up, which usually means the network hides devices from each other.
	IsolationSuspected bool   `json:"isolation_suspected"`
	Notice             string `json:"notice,omitempty"`
}

const isolationNotice = "Nothing but the router and this computer showed up. This network is probably " +
	"keeping devices hidden from each other (guest or client isolation), so this result means very " +
	"little: a camera could be connected here without appearing. Also look through the list of nearby " +
	"Wi-Fi networks for unfamiliar names, and check the room itself for lenses and unexplained devices."

// Network describes the interface the scan ran on.
type Network struct {
	Interface string `json:"interface"`
	Address   string `json:"address"`
	Subnet    string `json:"subnet"`
	Gateway   string `json:"gateway,omitempty"`
}

// Device is one device found on the network, what it revealed and how
// camera-like that is.
type Device struct {
	*score.Verdict // score, band and reasons; nil for this computer

	IP             string              `json:"ip"`
	MAC            string              `json:"mac,omitempty"`
	Role           string              `json:"role,omitempty"`
	Vendor         string              `json:"vendor,omitempty"`
	VendorBrand    string              `json:"vendor_brand,omitempty"`
	VendorCategory string              `json:"vendor_category,omitempty"`
	RandomizedMAC  bool                `json:"randomized_mac"`
	Hostnames      []string            `json:"hostnames,omitempty"`
	OpenPorts      []Port              `json:"open_ports,omitempty"`
	HTTP           []probe.HTTPInfo    `json:"http,omitempty"`
	RTSP           []probe.RTSPInfo    `json:"rtsp,omitempty"`
	MDNS           *discover.MDNSInfo  `json:"mdns,omitempty"`
	UPnP           *discover.SSDPInfo  `json:"upnp,omitempty"`
	ONVIF          *discover.ONVIFInfo `json:"onvif,omitempty"`
	Answered       bool                `json:"answered_probe"`
	InTable        bool                `json:"in_neighbor_table"`
}

// Port is an open port and what it is usually used for.
type Port struct {
	Port  int    `json:"port"`
	Label string `json:"label,omitempty"`
}

// Build assembles a Result from a finished scan.
func Build(version string, s *scan.Result) Result {
	r := Result{
		Version:   version,
		StartedAt: s.Started.UTC().Truncate(time.Second),
		Duration:  s.Elapsed.Round(100 * time.Millisecond).Seconds(),
		Network: Network{
			Interface: s.Info.Interface,
			Address:   s.Info.Addr.String(),
			Subnet:    s.Info.Prefix.String(),
		},
		Addresses: s.Plan.Size(),
		Devices:   []Device{},
	}
	if s.Info.Gateway.IsValid() {
		r.Network.Gateway = s.Info.Gateway.String()
	}
	for _, p := range s.Plan.Ranges {
		r.Scanned = append(r.Scanned, p.String())
	}
	for _, d := range s.Devices {
		r.Devices = append(r.Devices, device(d))
	}
	slices.SortStableFunc(r.Devices, func(a, b Device) int { return rank(b) - rank(a) })
	if !slices.ContainsFunc(r.Devices, func(d Device) bool { return d.Role == "" }) {
		r.Coverage = Coverage{IsolationSuspected: true, Notice: isolationNotice}
	}
	r.Notes = append(r.Notes, s.Plan.Notes...)
	r.Notes = append(r.Notes, s.Warnings...)
	return r
}

// rank orders devices for the report: by score, with unscored ones last.
func rank(d Device) int {
	if d.Verdict == nil {
		return -1
	}
	return d.Score
}

func device(d scan.Device) Device {
	out := Device{
		Verdict:        d.Score,
		IP:             d.IP.String(),
		Vendor:         d.Vendor.Org,
		VendorBrand:    d.Vendor.Brand,
		VendorCategory: d.Vendor.Category,
		RandomizedMAC:  d.Vendor.Randomized,
		Hostnames:      d.Hostnames(),
		HTTP:           d.HTTP,
		RTSP:           d.RTSP,
		MDNS:           d.MDNS,
		UPnP:           d.SSDP,
		ONVIF:          d.ONVIF,
		Answered:       d.Answered,
		InTable:        d.InTable,
	}
	if d.MAC != nil {
		out.MAC = d.MAC.String()
	}
	switch {
	case d.IsSelf:
		out.Role = RoleSelf
	case d.IsGateway:
		out.Role = RoleRouter
	}
	for _, p := range d.OpenPorts {
		out.OpenPorts = append(out.OpenPorts, Port{Port: p.Port, Label: p.Label})
	}
	return out
}

// WriteJSON writes r as indented JSON.
func WriteJSON(w io.Writer, r Result) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}

// WriteCombinedJSON writes a network scan and a Wi-Fi scan as one document.
// Either may be nil.
func WriteCombinedJSON(w io.Writer, r *Result, nearby *wifi.Result) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	err := enc.Encode(struct {
		Network *Result      `json:"network"`
		Wifi    *wifi.Result `json:"wifi"`
	}{r, nearby})
	if err != nil {
		return fmt.Errorf("writing JSON: %w", err)
	}
	return nil
}

// WriteText writes r for people: each device's score, the reasons for it and the
// facts behind them.
func WriteText(w io.Writer, r Result) error {
	var b strings.Builder
	fmt.Fprintf(&b, "Network: %s, this computer is %s (%s)\n", r.Network.Interface, r.Network.Address, r.Network.Subnet)
	if r.Network.Gateway != "" {
		fmt.Fprintf(&b, "Router:  %s\n", r.Network.Gateway)
	}
	fmt.Fprintf(&b, "Scanned: %s (%d addresses) in %.1fs\n\n", strings.Join(r.Scanned, ", "), r.Addresses, r.Duration)

	if r.Coverage.IsolationSuspected {
		fmt.Fprintf(&b, "IMPORTANT: %s\n\n", wrap(r.Coverage.Notice, 76))
	}
	writeSummary(&b, r.Devices)
	for _, d := range r.Devices {
		writeDevice(&b, d)
	}
	for _, n := range r.Notes {
		fmt.Fprintf(&b, "\nNote: %s\n", n)
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func writeSummary(b *strings.Builder, devices []Device) {
	var others, likely, worth int
	for _, d := range devices {
		if d.Role == "" {
			others++
		}
		if d.Verdict == nil {
			continue
		}
		switch d.Band {
		case score.BandLikely:
			likely++
		case score.BandWorth:
			worth++
		}
	}
	switch others {
	case 0:
		b.WriteString("No other devices answered on the parts of the network we could see.\n")
	case 1:
		b.WriteString("Found 1 other device.\n")
	default:
		fmt.Fprintf(b, "Found %d other devices.\n", others)
	}
	switch {
	case likely > 0 || worth > 0:
		fmt.Fprintf(b, "Likely camera: %d. Worth checking: %d.\n", likely, worth)
		b.WriteString("A score is a hint about where to look, not proof. Find those devices and look at them.\n")
	case others > 0:
		b.WriteString("Nothing camera-like was found on the parts of the network we could see.\n")
		b.WriteString("A camera can still be on another network, or record without using one.\n")
	}
}

// wrap breaks text into lines of at most width bytes where words allow.
func wrap(text string, width int) string {
	var b strings.Builder
	n := 0
	for i, word := range strings.Fields(text) {
		switch {
		case i == 0:
		case n+1+len(word) > width:
			b.WriteByte('\n')
			n = 0
		default:
			b.WriteByte(' ')
			n++
		}
		b.WriteString(word)
		n += len(word)
	}
	return b.String()
}

func writeDevice(b *strings.Builder, d Device) {
	fmt.Fprintf(b, "\n%s\n", strings.Join(identity(d), "  "))
	if d.Role == RoleSelf {
		return
	}
	if v := d.Verdict; v != nil {
		fmt.Fprintf(b, "    %s (score %d of 100)\n", v.Band, v.Score)
		for _, reason := range v.Reasons {
			fmt.Fprintf(b, "      %+4d  %s\n", reason.Points, reason.Text)
		}
	}
	for _, f := range facts(d) {
		fmt.Fprintf(b, "    %-12s %s\n", f.Label+":", f.Text)
	}
}

// identity names a device: its address, hardware address and what it is.
func identity(d Device) []string {
	mac := d.MAC
	if mac == "" {
		mac = "hardware address unknown"
	}
	head := []string{d.IP, mac}
	switch {
	case d.Role != "":
		head = append(head, d.Role)
	case d.RandomizedMAC:
		head = append(head, "private (randomized) address, usually a phone or laptop")
	case d.Vendor != "":
		head = append(head, d.Vendor)
	case d.MAC != "":
		head = append(head, "maker unknown")
	}
	return head
}

// Fact is one thing a device revealed about itself.
type Fact struct {
	Label string `json:"label"`
	Text  string `json:"text"`
}

// facts lists what a device revealed, in the order the reports show it.
func facts(d Device) []Fact {
	var out []Fact
	line := func(label, text string) {
		if text != "" {
			out = append(out, Fact{label, text})
		}
	}
	line("Names", strings.Join(d.Hostnames, ", "))
	var ports []string
	for _, p := range d.OpenPorts {
		if p.Label != "" {
			ports = append(ports, fmt.Sprintf("%d (%s)", p.Port, p.Label))
		} else {
			ports = append(ports, fmt.Sprint(p.Port))
		}
	}
	line("Open ports", strings.Join(ports, ", "))
	for _, h := range d.HTTP {
		line("Web page", describeHTTP(h))
	}
	for _, r := range d.RTSP {
		text := fmt.Sprintf("port %d answered (status %d)", r.Port, r.Status)
		if r.Server != "" {
			text += ", server " + quote(r.Server)
		}
		line("RTSP", text)
	}
	if d.ONVIF != nil {
		text := "answered an ONVIF discovery request"
		if d.ONVIF.VideoTransmitter {
			text = "announced itself as an ONVIF network video device"
		}
		line("ONVIF", text)
	}
	if d.UPnP != nil {
		for _, u := range d.UPnP.Devices {
			line("UPnP", strings.Join(nonEmpty(u.Manufacturer, u.ModelName, quote(u.FriendlyName), u.DeviceType), ", "))
		}
		if len(d.UPnP.Devices) == 0 && d.UPnP.Server != "" {
			line("UPnP", "server "+quote(d.UPnP.Server))
		}
	}
	if d.MDNS != nil {
		line("Bonjour", strings.Join(append(append([]string{}, d.MDNS.Services...), quoteAll(d.MDNS.Instances)...), ", "))
	}
	return out
}

func describeHTTP(h probe.HTTPInfo) string {
	parts := []string{fmt.Sprintf("port %d, status %d", h.Port, h.Status)}
	if h.Title != "" {
		parts = append(parts, "title "+quote(h.Title))
	}
	if h.Realm != "" {
		parts = append(parts, "login prompt "+quote(h.Realm))
	}
	if h.Server != "" {
		parts = append(parts, "server "+quote(h.Server))
	}
	if h.Location != "" {
		parts = append(parts, "redirects to "+quote(h.Location))
	}
	return strings.Join(parts, ", ")
}

func quote(s string) string {
	if s == "" {
		return ""
	}
	return `"` + s + `"`
}

func quoteAll(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		out = append(out, quote(s))
	}
	return out
}

func nonEmpty(in ...string) []string {
	var out []string
	for _, s := range in {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}
