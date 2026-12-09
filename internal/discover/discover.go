package discover

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"time"

	"github.com/AloysiousOrbegoso/camsweep/internal/arp"
	"github.com/AloysiousOrbegoso/camsweep/internal/netinfo"
)

// Options tune the sweep. Zero values take the defaults.
type Options struct {
	Workers     int           // concurrent probes (default 128)
	Ports       []int         // TCP ports tried per address (default DefaultPorts())
	DialTimeout time.Duration // per connection attempt (default 600ms)
	Settle      time.Duration // wait for late ARP replies before reading the table (default 1s)
	Listen      time.Duration // multicast (mDNS, SSDP, WS-Discovery) listen window (default 3s)
	Progress    func(done, total int)
}

func (o Options) withDefaults() Options {
	if o.Workers <= 0 {
		o.Workers = 128
	}
	if len(o.Ports) == 0 {
		o.Ports = DefaultPorts()
	}
	if o.DialTimeout <= 0 {
		o.DialTimeout = 600 * time.Millisecond
	}
	if o.Settle <= 0 {
		o.Settle = time.Second
	}
	if o.Listen <= 0 {
		o.Listen = 3 * time.Second
	}
	return o
}

// Host is a device found on the network.
type Host struct {
	IP        netip.Addr
	MAC       net.HardwareAddr // nil if unknown
	IsGateway bool
	IsSelf    bool
	Answered  bool // answered a TCP probe (connected or refused) or a multicast query
	InTable   bool // listed in the OS neighbor table

	MDNS  *MDNSInfo  // multicast DNS (Bonjour) announcements
	SSDP  *SSDPInfo  // SSDP/UPnP announcements and device description
	ONVIF *ONVIFInfo // ONVIF WS-Discovery match
}

// Result is the outcome of discovery.
type Result struct {
	Hosts    []Host
	Warnings []string // plain-language problems that made the result less complete
}

// Run sweeps the plan's addresses, reads the OS neighbor table and merges both.
// When ctx's deadline passes, Run returns what it found so far with a warning;
// when ctx is cancelled, it returns ctx's error.
func Run(ctx context.Context, info *netinfo.Info, plan netinfo.Plan, opts Options) (Result, error) {
	opts = opts.withDefaults()
	var res Result

	mc := make(chan multicastResult, 1)
	go func() { mc <- queryAll(ctx, info, plan, opts.Listen) }()
	answered := sweep(ctx, plan.Hosts(append([]netip.Addr{info.Addr}, info.LocalAddrs...)...), opts)
	m := <-mc
	res.Warnings = append(res.Warnings, m.warnings...)
	if errors.Is(ctx.Err(), context.Canceled) {
		return Result{}, ctx.Err()
	}
	if ctx.Err() == nil {
		select {
		case <-time.After(opts.Settle):
		case <-ctx.Done():
		}
	}
	if errors.Is(ctx.Err(), context.Canceled) {
		return Result{}, ctx.Err()
	}
	if ctx.Err() != nil {
		res.Warnings = append(res.Warnings,
			"The scan hit its time limit before finishing, so some devices may be missing. Try a longer --timeout.")
	}

	// Read the table even after the deadline: it is fast and holds what the sweep learned.
	tableCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	entries, err := arp.Read(tableCtx)
	if err != nil {
		res.Warnings = append(res.Warnings, fmt.Sprintf(
			"Could not read this computer's list of nearby devices (%v), so hardware addresses are missing and "+
				"devices that ignore connection attempts were not found.", err))
	}
	for a := range m.addrs() {
		answered[a] = true
	}
	res.Hosts = merge(info, plan, answered, entries)
	for i := range res.Hosts {
		h := &res.Hosts[i]
		h.MDNS, h.SSDP, h.ONVIF = m.mdns[h.IP], m.ssdp[h.IP], m.onvif[h.IP]
	}
	return res, nil
}

// merge combines sweep answers and neighbor-table entries into one host list,
// sorted by IP. Entries outside the plan or on other interfaces are dropped, and
// this computer is added with its own MAC (it is never in its own table).
func merge(info *netinfo.Info, plan netinfo.Plan, answered map[netip.Addr]bool, entries []arp.Entry) []Host {
	hosts := make(map[netip.Addr]*Host)
	get := func(a netip.Addr) *Host {
		h, ok := hosts[a]
		if !ok {
			h = &Host{IP: a, IsGateway: a == info.Gateway}
			hosts[a] = h
		}
		return h
	}
	for _, e := range entries {
		if !plan.Contains(e.IP) || e.IP == info.Addr || !onInterface(e, info) || !arp.UsableMAC(e.MAC) {
			continue
		}
		h := get(e.IP)
		h.MAC = e.MAC
		h.InTable = true
		// Another adapter of this computer on the same network (e.g. Wi-Fi next to Ethernet).
		h.IsSelf = info.IsLocal(e.IP, e.MAC)
	}
	for a, ok := range answered {
		if ok && plan.Contains(a) {
			h := get(a)
			h.Answered = true
			h.IsSelf = h.IsSelf || info.IsLocal(a, nil)
		}
	}
	self := get(info.Addr)
	self.IsSelf = true
	self.MAC = info.MAC

	out := make([]Host, 0, len(hosts))
	for _, h := range hosts {
		out = append(out, *h)
	}
	slices.SortFunc(out, func(a, b Host) int { return a.IP.Compare(b.IP) })
	return out
}

func onInterface(e arp.Entry, info *netinfo.Info) bool {
	if e.IfIndex != 0 && info.Index != 0 && e.IfIndex != info.Index {
		return false
	}
	if e.IfName != "" && info.Interface != "" && e.IfName != info.Interface {
		return false
	}
	return true
}
