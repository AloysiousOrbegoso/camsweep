package netinfo

import (
	"errors"
	"net"
	"net/netip"
	"os"
	"strings"
	"testing"
)

func info(prefix, addr, gw string) *Info {
	i := &Info{
		Interface: "wlan0",
		MAC:       net.HardwareAddr{0x02, 0, 0, 0, 0, 1},
		Addr:      netip.MustParseAddr(addr),
		Prefix:    netip.MustParsePrefix(prefix),
	}
	if gw != "" {
		i.Gateway = netip.MustParseAddr(gw)
	}
	return i
}

func TestPlanScan(t *testing.T) {
	tests := []struct {
		name      string
		info      *Info
		cidr      string
		want      []string
		wantSize  int
		wantNote  bool
		wantError string
	}{
		{name: "home /24", info: info("192.168.1.0/24", "192.168.1.20", "192.168.1.1"),
			want: []string{"192.168.1.0/24"}, wantSize: 254},
		{name: "/22 is scanned whole", info: info("10.0.0.0/22", "10.0.1.5", "10.0.0.1"),
			want: []string{"10.0.0.0/22"}, wantSize: 1022},
		{name: "hotel /16 capped to /24, gateway inside", info: info("10.20.0.0/16", "10.20.0.77", "10.20.0.1"),
			want: []string{"10.20.0.0/24"}, wantSize: 254, wantNote: true},
		{name: "hotel /16 capped, distant gateway added", info: info("10.20.0.0/16", "10.20.7.77", "10.20.0.1"),
			want: []string{"10.20.7.0/24", "10.20.0.1/32"}, wantSize: 255, wantNote: true},
		{name: "cidr inside subnet", info: info("192.168.0.0/22", "192.168.1.20", ""), cidr: "192.168.2.0/24",
			want: []string{"192.168.2.0/24"}, wantSize: 254},
		{name: "cidr is masked", info: info("192.168.1.0/24", "192.168.1.20", ""), cidr: "192.168.1.77/24",
			want: []string{"192.168.1.0/24"}, wantSize: 254},
		{name: "cidr /30", info: info("192.168.1.0/24", "192.168.1.20", ""), cidr: "192.168.1.4/30",
			want: []string{"192.168.1.4/30"}, wantSize: 2},
		{name: "cidr /31 has two hosts", info: info("192.168.1.0/24", "192.168.1.20", ""), cidr: "192.168.1.4/31",
			want: []string{"192.168.1.4/31"}, wantSize: 2},
		{name: "cidr /32", info: info("192.168.1.0/24", "192.168.1.20", ""), cidr: "192.168.1.9/32",
			want: []string{"192.168.1.9/32"}, wantSize: 1},
		{name: "cidr outside subnet", info: info("192.168.1.0/24", "192.168.1.20", ""), cidr: "8.8.8.0/24",
			wantError: "outside the network"},
		{name: "cidr wider than subnet", info: info("192.168.1.0/24", "192.168.1.20", ""), cidr: "192.168.0.0/23",
			wantError: "outside the network"},
		{name: "cidr too large", info: info("10.0.0.0/8", "10.1.1.1", ""), cidr: "10.1.0.0/16",
			wantError: "too large"},
		{name: "cidr ipv6", info: info("192.168.1.0/24", "192.168.1.20", ""), cidr: "fe80::/120",
			wantError: "IPv4"},
		{name: "cidr garbage", info: info("192.168.1.0/24", "192.168.1.20", ""), cidr: "nope",
			wantError: "not a valid range"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan, err := PlanScan(tt.info, tt.cidr)
			if tt.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantError) {
					t.Fatalf("got error %v, want one containing %q", err, tt.wantError)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, r := range plan.Ranges {
				got = append(got, r.String())
			}
			if strings.Join(got, ",") != strings.Join(tt.want, ",") {
				t.Errorf("ranges = %v, want %v", got, tt.want)
			}
			if plan.Size() != tt.wantSize {
				t.Errorf("size = %d, want %d", plan.Size(), tt.wantSize)
			}
			if (len(plan.Notes) > 0) != tt.wantNote {
				t.Errorf("notes = %q, wantNote %v", plan.Notes, tt.wantNote)
			}
		})
	}
}

func TestPlanHostsSkipsNetworkBroadcastAndSkipList(t *testing.T) {
	plan := Plan{Ranges: []netip.Prefix{netip.MustParsePrefix("192.168.1.0/29")}}
	got := plan.Hosts(netip.MustParseAddr("192.168.1.3"))
	want := "192.168.1.1 192.168.1.2 192.168.1.4 192.168.1.5 192.168.1.6"
	var s []string
	for _, a := range got {
		s = append(s, a.String())
	}
	if strings.Join(s, " ") != want {
		t.Errorf("hosts = %v, want %s", s, want)
	}
	if !plan.Contains(netip.MustParseAddr("192.168.1.7")) || plan.Contains(netip.MustParseAddr("192.168.1.8")) {
		t.Error("Contains is wrong at the range edges")
	}
}

func TestCheckLocal(t *testing.T) {
	ok := info("192.168.1.0/24", "192.168.1.20", "")
	if err := checkLocal(ok); err != nil {
		t.Errorf("wifi interface rejected: %v", err)
	}
	tun := info("10.8.0.0/24", "10.8.0.2", "")
	tun.MAC = nil
	if err := checkLocal(tun); !errors.Is(err, ErrNotLocal) {
		t.Errorf("tunnel: got %v, want ErrNotLocal", err)
	}
	p2p := info("10.8.0.2/32", "10.8.0.2", "")
	if err := checkLocal(p2p); !errors.Is(err, ErrNotLocal) {
		t.Errorf("/32: got %v, want ErrNotLocal", err)
	}
}

func TestParseProcNetRoute(t *testing.T) {
	f, err := os.Open("../../testdata/netinfo/linux_proc_net_route.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gw, err := parseProcNetRoute(f, "wlan0")
	if err != nil {
		t.Fatal(err)
	}
	if want := netip.MustParseAddr("192.168.1.1"); gw != want {
		t.Errorf("gateway = %s, want %s", gw, want)
	}

	if _, err := parseProcNetRoute(strings.NewReader("Iface\tDestination\n"), "wlan0"); !errors.Is(err, errNoGateway) {
		t.Errorf("empty table: got %v, want errNoGateway", err)
	}
}
