package netinfo

import (
	"fmt"
	"net/netip"
)

// MaxScanBits is the widest range CamSweep scans: a /22 (1024 addresses).
const MaxScanBits = 22

// Plan is the set of addresses a scan covers.
type Plan struct {
	Ranges []netip.Prefix // ranges scanned; a /32 marks a single extra host (e.g. a distant gateway)
	Notes  []string       // plain-language remarks about how the range was chosen
}

// PlanScan decides what to scan. cidr, if non-empty, must be an IPv4 range inside
// the interface's subnet and no larger than a /22. Without it the interface's subnet
// is scanned, or, if that is larger than a /22, the /24 around this computer plus
// the gateway.
func PlanScan(info *Info, cidr string) (Plan, error) {
	if cidr != "" {
		p, err := netip.ParsePrefix(cidr)
		if err != nil {
			return Plan{}, fmt.Errorf("--cidr %q is not a valid range such as 192.168.1.0/24", cidr)
		}
		p = p.Masked()
		switch {
		case !p.Addr().Is4():
			return Plan{}, fmt.Errorf("--cidr %s: only IPv4 ranges are supported", p)
		case p.Bits() < MaxScanBits:
			return Plan{}, fmt.Errorf("--cidr %s is too large; the largest range CamSweep scans is a /%d (1024 addresses)", p, MaxScanBits)
		case !info.Prefix.Contains(p.Addr()) || p.Bits() < info.Prefix.Bits():
			return Plan{}, fmt.Errorf("--cidr %s is outside the network you are connected to (%s); CamSweep only scans your local network", p, info.Prefix)
		}
		return Plan{Ranges: []netip.Prefix{p}}, nil
	}

	if info.Prefix.Bits() >= MaxScanBits {
		return Plan{Ranges: []netip.Prefix{info.Prefix}}, nil
	}

	local := netip.PrefixFrom(info.Addr, 24).Masked()
	plan := Plan{
		Ranges: []netip.Prefix{local},
		Notes: []string{fmt.Sprintf(
			"This network is very large (%s, %d addresses), as is common in hotels. "+
				"CamSweep scanned only the %d addresses nearest to you (%s)%s. "+
				"Use --cidr to choose a different part of the network.",
			info.Prefix, uint64(1)<<(32-info.Prefix.Bits()), 256, local, gatewayNote(info, local))},
	}
	if info.Gateway.IsValid() && !local.Contains(info.Gateway) {
		plan.Ranges = append(plan.Ranges, netip.PrefixFrom(info.Gateway, 32))
	}
	return plan, nil
}

func gatewayNote(info *Info, local netip.Prefix) string {
	if info.Gateway.IsValid() && !local.Contains(info.Gateway) {
		return " plus the router"
	}
	return ""
}

// Contains reports whether addr is inside any range of the plan.
func (p Plan) Contains(addr netip.Addr) bool {
	for _, r := range p.Ranges {
		if r.Contains(addr) {
			return true
		}
	}
	return false
}

// Hosts lists every host address in the plan, skipping network and broadcast
// addresses and the addresses in skip.
func (p Plan) Hosts(skip ...netip.Addr) []netip.Addr {
	skipped := make(map[netip.Addr]bool, len(skip))
	for _, a := range skip {
		skipped[a] = true
	}
	seen := make(map[netip.Addr]bool)
	var out []netip.Addr
	for _, r := range p.Ranges {
		for _, a := range hostsIn(r) {
			if !skipped[a] && !seen[a] {
				seen[a] = true
				out = append(out, a)
			}
		}
	}
	return out
}

// Size is the number of host addresses in the plan.
func (p Plan) Size() int { return len(p.Hosts()) }

func hostsIn(r netip.Prefix) []netip.Addr {
	if r.Bits() >= 31 {
		var out []netip.Addr
		for a := r.Addr(); r.Contains(a); a = a.Next() {
			out = append(out, a)
		}
		return out
	}
	network := r.Addr()
	var out []netip.Addr
	for a := network.Next(); r.Contains(a); a = a.Next() {
		if !r.Contains(a.Next()) { // last address is the broadcast address
			break
		}
		out = append(out, a)
	}
	return out
}
