package discover

import (
	"context"
	"net"
	"net/netip"
	"testing"
	"time"

	"github.com/AloysiousOrbegoso/camsweep/internal/arp"
	"github.com/AloysiousOrbegoso/camsweep/internal/netinfo"
)

func mac(s string) net.HardwareAddr {
	m, err := net.ParseMAC(s)
	if err != nil {
		panic(err)
	}
	return m
}

func TestMerge(t *testing.T) {
	info := &netinfo.Info{
		Interface: "wlan0",
		Index:     3,
		MAC:       mac("00:aa:00:00:00:14"),
		Addr:      netip.MustParseAddr("192.168.1.20"),
		Prefix:    netip.MustParsePrefix("192.168.1.0/24"),
		Gateway:   netip.MustParseAddr("192.168.1.1"),
		// This computer's Wi-Fi adapter, on the same network as the scanned Ethernet.
		LocalAddrs: []netip.Addr{netip.MustParseAddr("192.168.1.20"), netip.MustParseAddr("192.168.1.21")},
		LocalMACs:  []net.HardwareAddr{mac("00:aa:00:00:00:14"), mac("00:aa:00:00:00:15"), mac("00:aa:00:00:00:16")},
	}
	plan := netinfo.Plan{Ranges: []netip.Prefix{info.Prefix}}
	entries := []arp.Entry{
		{IP: netip.MustParseAddr("192.168.1.1"), MAC: mac("00:11:22:33:44:01"), IfIndex: 3},
		{IP: netip.MustParseAddr("192.168.1.30"), MAC: mac("00:11:22:33:44:1e"), IfName: "wlan0"},
		{IP: netip.MustParseAddr("192.168.1.255"), MAC: mac("ff:ff:ff:ff:ff:ff"), IfIndex: 3}, // broadcast
		{IP: netip.MustParseAddr("192.168.1.31"), MAC: mac("00:11:22:33:44:1f"), IfIndex: 9},  // other interface
		{IP: netip.MustParseAddr("192.168.1.32"), MAC: mac("00:11:22:33:44:20"), IfName: "docker0"},
		{IP: netip.MustParseAddr("172.17.0.2"), MAC: mac("02:42:ac:11:00:02")},               // outside plan
		{IP: netip.MustParseAddr("192.168.1.20"), MAC: mac("00:11:22:33:44:99"), IfIndex: 3}, // claims our IP
		{IP: netip.MustParseAddr("192.168.1.21"), MAC: mac("00:aa:00:00:00:15"), IfIndex: 3}, // our Wi-Fi adapter
		{IP: netip.MustParseAddr("192.168.1.22"), MAC: mac("00:aa:00:00:00:16"), IfIndex: 3}, // our MAC, other IP
	}
	answered := map[netip.Addr]bool{
		netip.MustParseAddr("192.168.1.30"): true,
		netip.MustParseAddr("192.168.1.40"): true, // answered but not (yet) in the table
		netip.MustParseAddr("10.0.0.1"):     true, // outside plan
	}

	got := merge(info, plan, answered, entries)

	want := []Host{
		{IP: netip.MustParseAddr("192.168.1.1"), MAC: mac("00:11:22:33:44:01"), IsGateway: true, InTable: true},
		{IP: netip.MustParseAddr("192.168.1.20"), MAC: info.MAC, IsSelf: true},
		{IP: netip.MustParseAddr("192.168.1.21"), MAC: mac("00:aa:00:00:00:15"), IsSelf: true, InTable: true},
		{IP: netip.MustParseAddr("192.168.1.22"), MAC: mac("00:aa:00:00:00:16"), IsSelf: true, InTable: true},
		{IP: netip.MustParseAddr("192.168.1.30"), MAC: mac("00:11:22:33:44:1e"), InTable: true, Answered: true},
		{IP: netip.MustParseAddr("192.168.1.40"), Answered: true},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d hosts, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.IP != w.IP || g.MAC.String() != w.MAC.String() || g.IsGateway != w.IsGateway ||
			g.IsSelf != w.IsSelf || g.InTable != w.InTable || g.Answered != w.Answered {
			t.Errorf("host %d:\n got  %+v\n want %+v", i, g, w)
		}
	}
}

func TestSweepFindsListener(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()
	port := ln.Addr().(*net.TCPAddr).Port

	lo := netip.MustParseAddr("127.0.0.1")
	opts := Options{Workers: 4, Ports: []int{port}, DialTimeout: time.Second}.withDefaults()
	var calls int
	opts.Progress = func(done, total int) { calls++ }

	got := sweep(context.Background(), []netip.Addr{lo}, opts)
	if !got[lo] {
		t.Errorf("listener on %s:%d not detected", lo, port)
	}
	if calls != 1 {
		t.Errorf("progress called %d times, want 1", calls)
	}
}

func TestSweepStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	addrs := make([]netip.Addr, 0, 300)
	for a := netip.MustParseAddr("198.51.100.1"); len(addrs) < 300; a = a.Next() { // TEST-NET-2, never routed
		addrs = append(addrs, a)
	}
	start := time.Now()
	sweep(ctx, addrs, Options{}.withDefaults())
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("cancelled sweep took %s", d)
	}
}
