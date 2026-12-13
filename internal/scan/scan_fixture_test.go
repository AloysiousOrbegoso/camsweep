package scan

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"sync"
	"testing"

	"github.com/AloysiousOrbegoso/camsweep/internal/discover"
	"github.com/AloysiousOrbegoso/camsweep/internal/probe"
)

func TestFixtureHostnames(t *testing.T) {
	mdns := func(names ...string) discover.Host {
		return discover.Host{MDNS: &discover.MDNSInfo{Hostnames: names}}
	}
	tests := []struct {
		name   string
		device Device
		want   []string
	}{
		{"nothing known", Device{}, nil},
		{"mDNS record without names", Device{Host: mdns()}, nil},
		{"NetBIOS only", Device{NetBIOS: "EXAMPLE-PC"}, []string{"EXAMPLE-PC"}},
		{"mDNS first, empty and repeated dropped",
			Device{Host: mdns("cam.local", "", "cam.local", "b.local"), NetBIOS: "EXAMPLE-PC"},
			[]string{"cam.local", "b.local", "EXAMPLE-PC"}},
		{"same name from both", Device{Host: mdns("nas"), NetBIOS: "nas"}, []string{"nas"}},
	}
	for _, tt := range tests {
		if got := tt.device.Hostnames(); !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

// fixtureIdentify is the only place these tests call identify. report is
// called from several workers, so updates are collected under a lock.
func fixtureIdentify(ctx context.Context, devices []Device, idx []int, ports []probe.PortSpec) (bool, []Progress) {
	var (
		mu      sync.Mutex
		updates []Progress
	)
	stopped := identify(ctx, devices, idx, ports, 2, func(p Progress) {
		mu.Lock()
		defer mu.Unlock()
		updates = append(updates, p)
	})
	return stopped, updates
}

func TestFixtureIdentifyLoopback(t *testing.T) {
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("<title>IP Camera</title>"))
	}))
	defer web.Close()
	port := web.Listener.Addr().(*net.TCPAddr).Port
	ports := []probe.PortSpec{{Port: port, Proto: probe.ProtoHTTP, Label: "web page"}}

	loopback := discover.Host{IP: netip.MustParseAddr("127.0.0.1")}
	devices := []Device{{Host: loopback}, {Host: loopback}, {Host: loopback}}
	stopped, updates := fixtureIdentify(context.Background(), devices, []int{0, 2}, ports)
	if stopped {
		t.Error("reported as stopped early")
	}
	for _, i := range []int{0, 2} {
		d := devices[i]
		if !slices.Equal(d.OpenPorts, ports) {
			t.Errorf("device %d: open ports %+v", i, d.OpenPorts)
		}
		if len(d.HTTP) != 1 || d.HTTP[0].Title != "IP Camera" {
			t.Errorf("device %d: HTTP %+v", i, d.HTTP)
		}
	}
	if d := devices[1]; len(d.OpenPorts) != 0 || len(d.HTTP) != 0 {
		t.Errorf("device left out of the list was probed: %+v", d)
	}

	var done []int
	for _, u := range updates {
		if u.Stage != StageIdentifying || u.Total != 2 {
			t.Errorf("unexpected update %+v", u)
		}
		done = append(done, u.Done)
	}
	// Workers may deliver their updates in either order.
	slices.Sort(done)
	if !slices.Equal(done, []int{0, 1, 2}) {
		t.Errorf("progress = %v", done)
	}
}

func TestFixtureIdentifyCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	devices := []Device{{Host: discover.Host{IP: netip.MustParseAddr("127.0.0.1")}}}
	stopped, _ := fixtureIdentify(ctx, devices, []int{0}, []probe.PortSpec{{Port: 80, Proto: probe.ProtoHTTP}})
	if !stopped {
		t.Error("a cancelled scan was not reported as stopped")
	}
	if len(devices[0].OpenPorts) != 0 {
		t.Errorf("probed after cancellation: %+v", devices[0].OpenPorts)
	}
}
