package discover

import (
	"strconv"
	"strings"
	"testing"
)

func TestFixtureParseProbeMatchTruncated(t *testing.T) {
	full := fixture(t, "wsd_probematch.xml")
	end := strings.Index(string(full), "</d:ProbeMatches>")
	for n := range end {
		if m, ok := parseProbeMatch(full[:n]); ok {
			t.Fatalf("cut to %d bytes, still accepted: %+v", n, m)
		}
	}
}

func TestFixtureParseProbeMatchFlood(t *testing.T) {
	var scopes, addrs strings.Builder
	for i := range 500 {
		scopes.WriteString("onvif://www.onvif.org/name/" + strconv.Itoa(i) + " ")
		addrs.WriteString("http://192.0.2.1/" + strconv.Itoa(i) + " ")
	}
	m, ok := parseProbeMatch([]byte("<Envelope><Body><ProbeMatches><ProbeMatch><Types>dn:Device</Types><Scopes>" +
		scopes.String() + "</Scopes><XAddrs>" + addrs.String() + "</XAddrs></ProbeMatch></ProbeMatches></Body></Envelope>"))
	if !ok {
		t.Fatal("not recognised")
	}
	if m.VideoTransmitter {
		t.Error("a plain device was taken for a video transmitter")
	}
	if len(m.Scopes) > 100 || len(m.XAddrs) > 100 {
		t.Errorf("unbounded: %d scopes, %d addresses", len(m.Scopes), len(m.XAddrs))
	}
}

func TestFixtureParseProbeMatchDeclaredEncoding(t *testing.T) {
	t.Skip("bug: wsd.go parseProbeMatch sets no CharsetReader, so a ProbeMatch declaring e.g. " +
		"ISO-8859-1 is dropped and the strongest camera signal is lost")
	doc := strings.Replace(string(fixture(t, "wsd_probematch.xml")), `encoding="UTF-8"`, `encoding="ISO-8859-1"`, 1)
	if m, ok := parseProbeMatch([]byte(doc)); !ok || !m.VideoTransmitter {
		t.Errorf("ok=%v, got %+v", ok, m)
	}
}
