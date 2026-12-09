package arp

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"net/netip"
	"os/exec"
	"syscall"

	"golang.org/x/net/route"
)

func readTable(ctx context.Context) ([]Entry, error) {
	entries, err := readRIB()
	if err == nil && len(filterUsable(entries)) > 0 {
		return entries, nil
	}
	// An empty result may be a parsing mistake rather than an empty table, so
	// cross-check with arp -an before trusting it.
	fallback, cmdErr := readArpCommand(ctx)
	if cmdErr != nil {
		if err == nil {
			return entries, nil
		}
		return nil, fmt.Errorf("reading neighbor table: sysctl: %v; arp -an: %w", err, cmdErr)
	}
	return fallback, nil
}

func readArpCommand(ctx context.Context) ([]Entry, error) {
	out, err := exec.CommandContext(ctx, "arp", "-an").Output()
	if err != nil {
		return nil, err
	}
	return ParseBSDArp(bytes.NewReader(out))
}

// readRIB reads ARP entries from the routing table: routes flagged RTF_LLINFO
// carry the neighbor's link-layer address as their gateway.
// TODO(verify on darwin)
func readRIB() ([]Entry, error) {
	typ := route.RIBType(syscall.NET_RT_FLAGS)
	b, err := route.FetchRIB(syscall.AF_INET, typ, syscall.RTF_LLINFO)
	if err != nil {
		return nil, err
	}
	msgs, err := route.ParseRIB(typ, b)
	if err != nil {
		return nil, err
	}
	var out []Entry
	for _, m := range msgs {
		rm, ok := m.(*route.RouteMessage)
		if !ok || len(rm.Addrs) <= syscall.RTAX_GATEWAY {
			continue
		}
		dst, ok := rm.Addrs[syscall.RTAX_DST].(*route.Inet4Addr)
		if !ok {
			continue
		}
		link, ok := rm.Addrs[syscall.RTAX_GATEWAY].(*route.LinkAddr)
		if !ok || len(link.Addr) != 6 {
			continue // incomplete
		}
		e := Entry{
			IP:      netip.AddrFrom4(dst.IP),
			MAC:     net.HardwareAddr(append([]byte(nil), link.Addr...)),
			IfName:  link.Name,
			IfIndex: link.Index,
		}
		if e.IfIndex == 0 {
			e.IfIndex = rm.Index
		}
		out = append(out, e)
	}
	return out, nil
}
