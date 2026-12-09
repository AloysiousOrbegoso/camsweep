package discover

import (
	"net/netip"
	"os"
	"strings"
	"testing"

	"golang.org/x/net/dns/dnsmessage"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("../../testdata/discover/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestMDNSQueryIsValid(t *testing.T) {
	q, err := mdnsQuery()
	if err != nil {
		t.Fatal(err)
	}
	var p dnsmessage.Parser
	if _, err := p.Start(q); err != nil {
		t.Fatal(err)
	}
	qs, err := p.AllQuestions()
	if err != nil {
		t.Fatal(err)
	}
	if len(qs) != len(mdnsServiceTypes()) || qs[0].Type != dnsmessage.TypePTR || qs[0].Class&0x8000 == 0 {
		t.Errorf("unexpected questions: %+v", qs)
	}
}

// mdnsResponse builds a response like a camera announcing RTSP and HTTP.
func mdnsResponse(t *testing.T, ip [4]byte) []byte {
	t.Helper()
	b := dnsmessage.NewBuilder(nil, dnsmessage.Header{Response: true, Authoritative: true})
	b.EnableCompression()
	name := func(s string) dnsmessage.Name { return dnsmessage.MustNewName(s) }
	hdr := func(n string, typ dnsmessage.Type) dnsmessage.ResourceHeader {
		return dnsmessage.ResourceHeader{Name: name(n), Type: typ, Class: dnsmessage.ClassINET, TTL: 120}
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(b.StartAnswers())
	must(b.PTRResource(hdr("_rtsp._tcp.local.", dnsmessage.TypePTR),
		dnsmessage.PTRResource{PTR: name("Front Door._rtsp._tcp.local.")}))
	must(b.PTRResource(hdr("_services._dns-sd._udp.local.", dnsmessage.TypePTR),
		dnsmessage.PTRResource{PTR: name("_http._tcp.local.")}))
	must(b.StartAdditionals())
	must(b.SRVResource(hdr("Front Door._rtsp._tcp.local.", dnsmessage.TypeSRV),
		dnsmessage.SRVResource{Port: 554, Target: name("front-cam.local.")}))
	must(b.TXTResource(hdr("Front Door._rtsp._tcp.local.", dnsmessage.TypeTXT),
		dnsmessage.TXTResource{TXT: []string{"md=EX-CAM-100", "path=/live"}}))
	must(b.AResource(hdr("front-cam.local.", dnsmessage.TypeA), dnsmessage.AResource{A: ip}))
	out, err := b.Finish()
	must(err)
	return out
}

func TestParseMDNS(t *testing.T) {
	cam := netip.MustParseAddr("192.168.1.64")
	out := map[netip.Addr]*MDNSInfo{}
	parseMDNS(cam, mdnsResponse(t, cam.As4()), out)

	got := out[cam]
	if got == nil {
		t.Fatal("no entry for the camera")
	}
	want := MDNSInfo{
		Hostnames: []string{"front-cam.local"},
		Services:  []string{"_rtsp._tcp", "_http._tcp"},
		Instances: []string{"Front Door"},
		TXT:       []string{"md=EX-CAM-100", "path=/live"},
	}
	if strings.Join(got.Hostnames, ",") != strings.Join(want.Hostnames, ",") ||
		strings.Join(got.Services, ",") != strings.Join(want.Services, ",") ||
		strings.Join(got.Instances, ",") != strings.Join(want.Instances, ",") ||
		strings.Join(got.TXT, ",") != strings.Join(want.TXT, ",") {
		t.Errorf("got %+v\nwant %+v", *got, want)
	}

	// A record pointing elsewhere: the hostname is not attributed to the sender.
	other := map[netip.Addr]*MDNSInfo{}
	parseMDNS(netip.MustParseAddr("192.168.1.10"), mdnsResponse(t, cam.As4()), other)
	if h := other[netip.MustParseAddr("192.168.1.10")]; h == nil || len(h.Hostnames) != 0 {
		t.Errorf("hostname misattributed: %+v", h)
	}

	// Queries and garbage are ignored.
	none := map[netip.Addr]*MDNSInfo{}
	q, _ := mdnsQuery()
	parseMDNS(cam, q, none)
	parseMDNS(cam, []byte("garbage"), none)
	if len(none) != 0 {
		t.Errorf("non-responses recorded: %+v", none)
	}
}

func TestParseSSDP(t *testing.T) {
	cam := netip.MustParseAddr("192.168.1.64")
	out := map[netip.Addr]*SSDPInfo{}
	parseSSDP(cam, fixture(t, "ssdp_reply.txt"), out)
	got := out[cam]
	if got == nil || got.Server != "Linux/3.10 UPnP/1.0 IPCamera/1.0" ||
		len(got.Types) != 1 || len(got.locations) != 1 || got.locations[0] != "http://192.168.1.64:49152/rootDesc.xml" {
		t.Errorf("got %+v", got)
	}
}

func TestSafeLocation(t *testing.T) {
	cam := netip.MustParseAddr("192.168.1.64")
	tests := map[string]bool{
		"http://192.168.1.64:49152/rootDesc.xml": true,
		"http://192.168.1.65:49152/rootDesc.xml": false, // another device
		"http://camera.example.com/desc.xml":     false, // would need DNS
		"https://192.168.1.64/desc.xml":          false,
		"http://user:pw@192.168.1.64/desc.xml":   false,
		"http://8.8.8.8/desc.xml":                false,
		"::not a url":                            false,
	}
	for loc, want := range tests {
		if got := safeLocation(loc, cam); got != want {
			t.Errorf("safeLocation(%q) = %v, want %v", loc, got, want)
		}
	}
}

func TestParseDescription(t *testing.T) {
	d, err := parseDescription(strings.NewReader(string(fixture(t, "upnp_description.xml"))))
	if err != nil {
		t.Fatal(err)
	}
	if d.FriendlyName != "Example IP Camera" || d.Manufacturer != "Example Vision" ||
		d.ModelName != "EX-CAM-100" || d.Description != "Network Camera" ||
		d.DeviceType != "urn:schemas-upnp-org:device:Basic:1" {
		t.Errorf("got %+v", d)
	}
}

func TestParseProbeMatch(t *testing.T) {
	m, ok := parseProbeMatch(fixture(t, "wsd_probematch.xml"))
	if !ok {
		t.Fatal("ProbeMatch not recognised")
	}
	if !m.VideoTransmitter || len(m.Scopes) != 4 || len(m.XAddrs) != 1 ||
		!strings.Contains(strings.Join(m.Scopes, " "), "hardware/EX-CAM-100") {
		t.Errorf("got %+v", m)
	}
	if _, ok := parseProbeMatch([]byte(wsdProbe)); ok {
		t.Error("our own Probe was taken for a ProbeMatch")
	}
}

func TestNewUUID(t *testing.T) {
	a, b := newUUID(), newUUID()
	if a == b || len(a) != 36 || a[14] != '4' {
		t.Errorf("bad UUIDs %q %q", a, b)
	}
}
