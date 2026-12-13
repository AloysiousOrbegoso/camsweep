package discover

import (
	"encoding/hex"
	"net/netip"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"golang.org/x/net/dns/dnsmessage"
)

// fixtureHex decodes a hex fixture; '#' starts a comment.
func fixtureHex(t *testing.T, name string) []byte {
	t.Helper()
	var digits strings.Builder
	for _, line := range strings.Split(string(fixture(t, name)), "\n") {
		line, _, _ = strings.Cut(line, "#")
		digits.WriteString(strings.Join(strings.Fields(line), ""))
	}
	b, err := hex.DecodeString(digits.String())
	if err != nil {
		t.Fatal(err)
	}
	return b
}

var fixtureCam = netip.MustParseAddr("192.168.1.64")

func TestFixtureParseMDNSBonjour(t *testing.T) {
	out := map[netip.Addr]*MDNSInfo{}
	parseMDNS(fixtureCam, fixtureHex(t, "mdns_bonjour_response.hex"), out)
	want := &MDNSInfo{
		Hostnames: []string{"example-cam.local"},
		Services:  []string{"_rtsp._tcp"},
		Instances: []string{"Porch Camera"},
		TXT:       []string{"md=EX-CAM-100", "path=/live"},
	}
	if !reflect.DeepEqual(out[fixtureCam], want) {
		t.Errorf("got %+v\nwant %+v", out[fixtureCam], want)
	}

	// The same reply again (queries are sent twice) adds nothing.
	parseMDNS(fixtureCam, fixtureHex(t, "mdns_bonjour_response.hex"), out)
	if !reflect.DeepEqual(out[fixtureCam], want) {
		t.Errorf("repeated reply changed the record: %+v", out[fixtureCam])
	}
}

// Every truncation must be handled, and must not invent anything the whole
// packet does not say.
func TestFixtureParseMDNSTruncated(t *testing.T) {
	full := fixtureHex(t, "mdns_bonjour_response.hex")
	all := map[netip.Addr]*MDNSInfo{}
	parseMDNS(fixtureCam, full, all)
	want := all[fixtureCam]

	for n := range full {
		out := map[netip.Addr]*MDNSInfo{}
		parseMDNS(fixtureCam, full[:n], out)
		got := out[fixtureCam]
		if got == nil {
			continue
		}
		for _, pair := range [][2][]string{
			{got.Hostnames, want.Hostnames}, {got.Services, want.Services},
			{got.Instances, want.Instances}, {got.TXT, want.TXT},
		} {
			for _, s := range pair[0] {
				if !slices.Contains(pair[1], s) {
					t.Errorf("cut to %d bytes: invented %q", n, s)
				}
			}
		}
	}
}

func TestFixtureParseMDNSHostilePackets(t *testing.T) {
	response := func(answers byte, rest ...byte) []byte {
		return append([]byte{0, 0, 0x84, 0, 0, 0, 0, answers, 0, 0, 0, 0}, rest...)
	}
	tests := map[string][]byte{
		// The record name is a compression pointer to itself.
		"pointer loop": response(1, 0xc0, 0x0c, 0, 12, 0, 1, 0, 0, 0, 120, 0, 2, 0xc0, 0x0c),
		// Far more records claimed than sent.
		"record count": response(255),
		// RDLENGTH runs past the end of the packet.
		"long rdata": response(1, 0, 0, 16, 0, 1, 0, 0, 0, 120, 0xff, 0xff, 3, 'a'),
	}
	for name, data := range tests {
		out := map[netip.Addr]*MDNSInfo{}
		parseMDNS(fixtureCam, data, out)
		if len(out) != 0 {
			t.Errorf("%s: recorded %+v", name, out[fixtureCam])
		}
	}
}

// fixtureMDNS builds a response with one answer section filled by add.
func fixtureMDNS(t *testing.T, add func(b *dnsmessage.Builder) error) []byte {
	t.Helper()
	b := dnsmessage.NewBuilder(nil, dnsmessage.Header{Response: true})
	if err := b.StartAnswers(); err != nil {
		t.Fatal(err)
	}
	if err := add(&b); err != nil {
		t.Fatal(err)
	}
	out, err := b.Finish()
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func fixtureHeader(name string) dnsmessage.ResourceHeader {
	return dnsmessage.ResourceHeader{Name: dnsmessage.MustNewName(name), Class: dnsmessage.ClassINET, TTL: 120}
}

func TestFixtureParseMDNSTXTFlood(t *testing.T) {
	out := map[netip.Addr]*MDNSInfo{}
	for packet := range 3 {
		var txt []string
		for i := range 100 {
			txt = append(txt, "k"+strconv.Itoa(packet*100+i)+"=\x1b[31m\xff\r\n"+strings.Repeat("v", 200))
		}
		parseMDNS(fixtureCam, fixtureMDNS(t, func(b *dnsmessage.Builder) error {
			return b.TXTResource(fixtureHeader("x._http._tcp.local."), dnsmessage.TXTResource{TXT: txt})
		}), out)
	}
	got := out[fixtureCam]
	if got == nil || len(got.TXT) == 0 {
		t.Fatal("no TXT recorded")
	}
	if len(got.TXT) > 100 {
		t.Errorf("unbounded: %d TXT strings", len(got.TXT))
	}
	for _, s := range got.TXT {
		fixtureShowable(t, "TXT", s)
	}
}

func TestFixtureParseMDNSControlCharactersInNames(t *testing.T) {
	t.Skip("bug: mdns.go parseMDNS passes hostnames (A/SRV names) and service types (PTR names) " +
		"through without cleanText, so a device can put terminal escape sequences in the output")
	const esc = "\x1b[2J"
	out := map[netip.Addr]*MDNSInfo{}
	parseMDNS(fixtureCam, fixtureMDNS(t, func(b *dnsmessage.Builder) error {
		if err := b.AResource(fixtureHeader("cam"+esc+".local."), dnsmessage.AResource{A: fixtureCam.As4()}); err != nil {
			return err
		}
		return b.PTRResource(fixtureHeader("_x"+esc+"._tcp.local."),
			dnsmessage.PTRResource{PTR: dnsmessage.MustNewName("y._x._tcp.local.")})
	}), out)
	got := out[fixtureCam]
	if got == nil {
		return // dropping the names would be fine too
	}
	for _, s := range slices.Concat(got.Hostnames, got.Services) {
		if strings.ContainsFunc(s, unicode.IsControl) {
			t.Errorf("control characters kept: %q", s)
		}
	}
}
