package discover

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
	"unicode"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/AloysiousOrbegoso/camsweep/internal/netinfo"
)

func hardenPrintable(t *testing.T, what string, list []string) {
	t.Helper()
	for _, s := range list {
		if strings.ContainsFunc(s, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) }) {
			t.Errorf("%s keeps control characters: %q", what, s)
		}
	}
}

func hardenPTR(t *testing.T, records [][2]string, hosts []string, ip netip.Addr) []byte {
	t.Helper()
	b := dnsmessage.NewBuilder(nil, dnsmessage.Header{Response: true})
	b.EnableCompression()
	if err := b.StartAnswers(); err != nil {
		t.Fatal(err)
	}
	hdr := func(n string, typ dnsmessage.Type) dnsmessage.ResourceHeader {
		return dnsmessage.ResourceHeader{Name: dnsmessage.MustNewName(n), Type: typ, Class: dnsmessage.ClassINET}
	}
	for _, r := range records {
		if err := b.PTRResource(hdr(r[0], dnsmessage.TypePTR), dnsmessage.PTRResource{PTR: dnsmessage.MustNewName(r[1])}); err != nil {
			t.Fatal(err)
		}
	}
	for _, h := range hosts {
		if err := b.AResource(hdr(h, dnsmessage.TypeA), dnsmessage.AResource{A: ip.As4()}); err != nil {
			t.Fatal(err)
		}
	}
	out, err := b.Finish()
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestHardenMDNSNamesAreCleaned(t *testing.T) {
	cam := netip.MustParseAddr("192.168.1.64")
	out := map[netip.Addr]*MDNSInfo{}
	parseMDNS(cam, hardenPTR(t, [][2]string{
		{"_x\x1b[2J._tcp.local.", "a\u009b31m._x._tcp.local."},
		{"_services._dns-sd._udp.local.", "_y\x1b]0;pwn\x07._tcp.local."},
	}, []string{"cam\x1b[31m\u202e.local."}, cam), out)
	got := out[cam]
	if got == nil || len(got.Hostnames) == 0 || len(got.Services) == 0 {
		t.Fatalf("nothing recorded: %+v", got)
	}
	hardenPrintable(t, "hostname", got.Hostnames)
	hardenPrintable(t, "service", got.Services)
	hardenPrintable(t, "instance", got.Instances)
}

func TestHardenMDNSListsAreCapped(t *testing.T) {
	cam := netip.MustParseAddr("192.168.1.64")
	out := map[netip.Addr]*MDNSInfo{}
	for p := range 5 {
		var recs [][2]string
		var hosts []string
		for i := range 100 {
			n := fmt.Sprintf("%d-%d", p, i)
			recs = append(recs, [2]string{"_s" + n + "._tcp.local.", "i" + n + "._tcp.local."})
			hosts = append(hosts, "h"+n+".local.")
		}
		parseMDNS(cam, hardenPTR(t, recs, hosts, cam), out)
	}
	got := out[cam]
	if len(got.Hostnames) > 32 || len(got.Services) > 32 || len(got.Instances) > 32 {
		t.Errorf("uncapped: %d hostnames, %d services, %d instances",
			len(got.Hostnames), len(got.Services), len(got.Instances))
	}
}

func TestHardenProbeMatch(t *testing.T) {
	var types strings.Builder
	for i := range 2000 {
		fmt.Fprintf(&types, "t:T%d ", i)
	}
	m, ok := parseProbeMatch([]byte("<Envelope><Body><ProbeMatches><ProbeMatch><Types>" + types.String() +
		"dn:NetworkVideoTransmitter</Types><Scopes>a\u009b2J\u202eb</Scopes></ProbeMatch></ProbeMatches></Body></Envelope>"))
	if !ok {
		t.Fatal("not recognised")
	}
	if len(m.Types) > 20 {
		t.Errorf("%d types kept", len(m.Types))
	}
	if !m.VideoTransmitter {
		t.Error("video transmitter lost behind the cap")
	}
	hardenPrintable(t, "scope", m.Scopes)
}

// A device that floods the reply socket must not make us keep everything it sends.
func TestHardenMulticastRepliesAreBounded(t *testing.T) {
	dev, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Close()
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 2048)
		_, from, err := dev.ReadFromUDPAddrPort(buf)
		if err != nil {
			return
		}
		for i := range 1000 {
			_, _ = dev.WriteToUDPAddrPort(buf[:100], from)
			if i%20 == 0 {
				time.Sleep(time.Millisecond) // let the reader keep up
			}
		}
	}()
	info := &netinfo.Info{Addr: netip.MustParseAddr("127.0.0.1")}
	group := dev.LocalAddr().(*net.UDPAddr).AddrPort()
	pkts, err := askMulticast(context.Background(), info, group, 1, make([]byte, 100), 900*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	dev.Close()
	<-done
	if len(pkts) > maxRepliesPerSender {
		t.Errorf("kept %d replies from one sender", len(pkts))
	}
}

// Slow description servers must not eat the whole scan.
func TestHardenDescriptionFetchHasABudget(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)

	s := &SSDPInfo{}
	for i := range 5 {
		s.locations = append(s.locations, fmt.Sprintf("%s/%d", srv.URL, i))
	}
	found := map[netip.Addr]*SSDPInfo{netip.MustParseAddr("127.0.0.1"): s}
	start := time.Now()
	fetchDescriptions(context.Background(), found, 300*time.Millisecond)
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("took %v", d)
	}
}
