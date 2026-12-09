package report

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/AloysiousOrbegoso/camsweep/internal/discover"
	"github.com/AloysiousOrbegoso/camsweep/internal/netinfo"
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
	Devices   []Device  `json:"devices"`
	Notes     []string  `json:"notes,omitempty"`
}

// Network describes the interface the scan ran on.
type Network struct {
	Interface string `json:"interface"`
	Address   string `json:"address"`
	Subnet    string `json:"subnet"`
	Gateway   string `json:"gateway,omitempty"`
}

// Device is one device found on the network.
type Device struct {
	IP       string `json:"ip"`
	MAC      string `json:"mac,omitempty"`
	Role     string `json:"role,omitempty"`
	Answered bool   `json:"answered_probe"`
	InTable  bool   `json:"in_neighbor_table"`
}

// Build assembles a Result.
func Build(version string, started time.Time, elapsed time.Duration, info *netinfo.Info, plan netinfo.Plan, res discover.Result) Result {
	r := Result{
		Version:   version,
		StartedAt: started.UTC().Truncate(time.Second),
		Duration:  elapsed.Round(100 * time.Millisecond).Seconds(),
		Network: Network{
			Interface: info.Interface,
			Address:   info.Addr.String(),
			Subnet:    info.Prefix.String(),
		},
		Addresses: plan.Size(),
		Devices:   []Device{},
	}
	if info.Gateway.IsValid() {
		r.Network.Gateway = info.Gateway.String()
	}
	for _, p := range plan.Ranges {
		r.Scanned = append(r.Scanned, p.String())
	}
	for _, h := range res.Hosts {
		d := Device{IP: h.IP.String(), Answered: h.Answered, InTable: h.InTable}
		if h.MAC != nil {
			d.MAC = h.MAC.String()
		}
		switch {
		case h.IsSelf:
			d.Role = RoleSelf
		case h.IsGateway:
			d.Role = RoleRouter
		}
		r.Devices = append(r.Devices, d)
	}
	r.Notes = append(r.Notes, plan.Notes...)
	r.Notes = append(r.Notes, res.Warnings...)
	return r
}

// WriteJSON writes r as indented JSON.
func WriteJSON(w io.Writer, r Result) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}

// WriteText writes r for people.
func WriteText(w io.Writer, r Result) error {
	var b strings.Builder
	fmt.Fprintf(&b, "Network: %s, this computer is %s (%s)\n", r.Network.Interface, r.Network.Address, r.Network.Subnet)
	if r.Network.Gateway != "" {
		fmt.Fprintf(&b, "Router:  %s\n", r.Network.Gateway)
	}
	fmt.Fprintf(&b, "Scanned: %s (%d addresses) in %.1fs\n\n", strings.Join(r.Scanned, ", "), r.Addresses, r.Duration)

	others := 0
	for _, d := range r.Devices {
		if d.Role != RoleSelf && d.Role != RoleRouter {
			others++
		}
	}
	switch others {
	case 0:
		b.WriteString("No other devices answered on the parts of the network we could see.\n")
	case 1:
		b.WriteString("Found 1 other device:\n")
	default:
		fmt.Fprintf(&b, "Found %d other devices:\n", others)
	}

	tw := tabwriter.NewWriter(&b, 0, 0, 3, ' ', 0)
	fmt.Fprintln(tw, "  IP ADDRESS\tHARDWARE ADDRESS\tNOTE")
	for _, d := range r.Devices {
		mac := d.MAC
		if mac == "" {
			mac = "unknown"
		}
		fmt.Fprintf(tw, "  %s\t%s\t%s\n", d.IP, mac, d.Role)
	}
	tw.Flush()

	b.WriteString("\nThis version only lists devices. Telling cameras apart from other devices comes in a later version.\n")
	for _, n := range r.Notes {
		fmt.Fprintf(&b, "\nNote: %s\n", n)
	}
	_, err := io.WriteString(w, b.String())
	return err
}
