package discover

import (
	"context"
	"fmt"
	"net/netip"
	"sync"
	"time"

	"github.com/AloysiousOrbegoso/camsweep/internal/netinfo"
)

type multicastResult struct {
	mdns     map[netip.Addr]*MDNSInfo
	ssdp     map[netip.Addr]*SSDPInfo
	onvif    map[netip.Addr]*ONVIFInfo
	warnings []string
}

// addrs lists every device that answered any multicast query.
func (m multicastResult) addrs() map[netip.Addr]bool {
	out := map[netip.Addr]bool{}
	for a := range m.mdns {
		out[a] = true
	}
	for a := range m.ssdp {
		out[a] = true
	}
	for a := range m.onvif {
		out[a] = true
	}
	return out
}

// queryAll runs the mDNS, SSDP and WS-Discovery queries at the same time.
// Replies from outside the plan, or from this computer, are dropped.
func queryAll(ctx context.Context, info *netinfo.Info, plan netinfo.Plan, window time.Duration) multicastResult {
	var (
		res multicastResult
		wg  sync.WaitGroup
		mu  sync.Mutex
	)
	warn := func(what string, err error) {
		mu.Lock()
		res.warnings = append(res.warnings, fmt.Sprintf(
			"Could not ask devices to announce themselves over %s (%v); some device details may be missing.", what, err))
		mu.Unlock()
	}
	wg.Add(3)
	go func() {
		defer wg.Done()
		m, err := queryMDNS(ctx, info, window)
		if err != nil {
			warn("multicast DNS", err)
		}
		res.mdns = m
	}()
	go func() {
		defer wg.Done()
		s, err := querySSDP(ctx, info, plan, window)
		if err != nil {
			warn("UPnP", err)
		}
		res.ssdp = s
	}()
	go func() {
		defer wg.Done()
		o, err := queryWSD(ctx, info, plan, window)
		if err != nil {
			warn("ONVIF discovery", err)
		}
		res.onvif = o
	}()
	wg.Wait()

	keep := func(a netip.Addr) bool { return plan.Contains(a) && !info.IsLocal(a, nil) }
	for a := range res.mdns {
		if !keep(a) {
			delete(res.mdns, a)
		}
	}
	for a := range res.ssdp {
		if !keep(a) {
			delete(res.ssdp, a)
		}
	}
	for a := range res.onvif {
		if !keep(a) {
			delete(res.onvif, a)
		}
	}
	return res
}
