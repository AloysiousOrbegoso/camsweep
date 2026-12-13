package discover

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/AloysiousOrbegoso/camsweep/internal/probe"
)

// fixtureShowable fails the test if device-supplied text is unsafe to print.
func fixtureShowable(t *testing.T, what, s string) {
	t.Helper()
	if !utf8.ValidString(s) || strings.ContainsFunc(s, unicode.IsControl) {
		t.Errorf("%s is not safe to show: %q", what, s)
	}
}

func fixtureDescriptionServer(t *testing.T, h http.HandlerFunc) (url string, client *http.Client) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv.URL + "/rootDesc.xml", probe.NewLocalHTTPClient(5 * time.Second)
}

func TestFixtureFetchDescription(t *testing.T) {
	body := fixture(t, "upnp_description.xml")
	url, client := fixtureDescriptionServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/rootDesc.xml" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		if r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Error("credentials were sent")
		}
		w.Write(body)
	})
	d, err := fetchDescription(context.Background(), client, url)
	if err != nil {
		t.Fatal(err)
	}
	if d.FriendlyName != "Example IP Camera" || d.ModelName != "EX-CAM-100" {
		t.Errorf("got %+v", d)
	}
}

func TestFixtureFetchDescriptionRejects(t *testing.T) {
	var followed atomic.Int64
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		followed.Add(1)
	}))
	defer other.Close()

	body := fixture(t, "upnp_description.xml")
	tests := map[string]http.HandlerFunc{
		"not found": func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			w.Write(body)
		},
		"redirect": func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, other.URL+"/rootDesc.xml", http.StatusFound)
		},
		"empty body": func(http.ResponseWriter, *http.Request) {},
		"not xml":    func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "login required") },
		"cut off":    func(w http.ResponseWriter, _ *http.Request) { w.Write(body[:len(body)/2]) },
	}
	for name, h := range tests {
		t.Run(name, func(t *testing.T) {
			url, client := fixtureDescriptionServer(t, h)
			if d, err := fetchDescription(context.Background(), client, url); err == nil {
				t.Errorf("accepted: %+v", d)
			}
		})
	}
	if n := followed.Load(); n != 0 {
		t.Errorf("redirect was followed %d times", n)
	}
}

// A device that never stops sending must not keep the scanner reading.
func TestFixtureFetchDescriptionEndlessBody(t *testing.T) {
	url, client := fixtureDescriptionServer(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "<root><device><friendlyName>Endless</friendlyName>")
		chunk := []byte(strings.Repeat("<x></x>", 4096))
		for r.Context().Err() == nil {
			if _, err := w.Write(chunk); err != nil {
				return
			}
		}
	})
	// The client's own timeout is 5s; the size limit should end this well before.
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	d, err := fetchDescription(ctx, client, url)
	if ctx.Err() != nil {
		t.Fatal("still reading when the context expired")
	}
	if err == nil {
		fixtureShowable(t, "friendly name", d.FriendlyName)
	}
}

func TestFixtureParseDescriptionNested(t *testing.T) {
	d, err := parseDescription(strings.NewReader(string(fixture(t, "upnp_description_nested.xml"))))
	if err != nil {
		t.Fatal(err)
	}
	if d.FriendlyName != "Example Camera & Recorder" || d.ModelName != "EX-NVR-200" ||
		d.DeviceType != "urn:schemas-upnp-org:device:Basic:1" || d.ModelNumber != "2.0" {
		t.Errorf("root device: got %+v", d)
	}
	if d.Description != "" {
		t.Errorf("took a field from an embedded device: %q", d.Description)
	}
	if strings.Contains(d.Manufacturer, "Expanded") {
		t.Errorf("custom DTD entity was expanded: %q", d.Manufacturer)
	}
}

func TestFixtureParseDescriptionHostileText(t *testing.T) {
	doc := "<root><device><friendlyName>a\r\n\tb" + strings.Repeat("é", 5000) +
		"</friendlyName><manufacturer>x&#x7f;y</manufacturer></device></root>"
	d, err := parseDescription(strings.NewReader(doc))
	if err != nil {
		t.Fatal(err)
	}
	fixtureShowable(t, "friendly name", d.FriendlyName)
	fixtureShowable(t, "manufacturer", d.Manufacturer)
	if n := utf8.RuneCountInString(d.FriendlyName); n > 200 {
		t.Errorf("friendly name not shortened: %d characters", n)
	}
}

func TestFixtureParseDescriptionLegacyEncoding(t *testing.T) {
	doc := "<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?>" +
		"<root><device><friendlyName>Cam\xe9ra</friendlyName><modelName>EX-CAM-100</modelName></device></root>"
	d, err := parseDescription(strings.NewReader(doc))
	if err != nil {
		t.Fatal(err)
	}
	if d.ModelName != "EX-CAM-100" || d.FriendlyName != "Caméra" {
		t.Errorf("got %+v", d)
	}
}

func TestFixtureParseDescriptionInvalidBytes(t *testing.T) {
	for name, declaration := range map[string]string{
		"no declaration":     "",
		"wrongly says UTF-8": `<?xml version="1.0" encoding="UTF-8"?>`,
		"GB2312":             `<?xml version="1.0" encoding="GB2312"?>`,
	} {
		t.Run(name, func(t *testing.T) {
			doc := declaration + "<root><device><friendlyName>Cam\xc9\xe3</friendlyName>" +
				"<modelName>EX-CAM-100</modelName></device></root>"
			d, err := parseDescription(strings.NewReader(doc))
			if err != nil {
				t.Fatal(err)
			}
			if d.ModelName != "EX-CAM-100" || !strings.HasPrefix(d.FriendlyName, "Cam") {
				t.Errorf("got %+v", d)
			}
			fixtureShowable(t, "friendly name", d.FriendlyName)
		})
	}
}

func TestFixtureParseDescriptionConnectionHeldOpen(t *testing.T) {
	for name, head := range map[string]string{
		"plain":           "",
		"Latin-1":         `<?xml version="1.0" encoding="ISO-8859-1"?>`,
		"other":           `<?xml version="1.0" encoding="GB2312"?>`,
		"invalid unnamed": "",
	} {
		t.Run(name, func(t *testing.T) {
			friendly := "Camera"
			if name != "plain" {
				friendly = "Cam\xe9ra"
			}
			// The device sends the document, then stays silent without closing.
			pr, pw := io.Pipe()
			defer pw.Close()
			go io.WriteString(pw, head+"<root><device><friendlyName>"+friendly+
				"</friendlyName><modelName>EX-CAM-100</modelName></device></root>")

			done := make(chan UPnPDevice, 1)
			go func() {
				d, _ := parseDescription(pr)
				done <- d
			}()
			select {
			case d := <-done:
				if d.ModelName != "EX-CAM-100" {
					t.Errorf("got %+v", d)
				}
			case <-time.After(2 * time.Second):
				t.Error("waited for the device to close the connection")
			}
		})
	}
}

func TestFixtureParseSSDPIgnoresNonReplies(t *testing.T) {
	cam := netip.MustParseAddr("192.168.1.64")
	out := map[netip.Addr]*SSDPInfo{}
	for _, data := range [][]byte{
		fixture(t, "ssdp_notify.txt"), // an unsolicited announcement is a request, not a reply
		[]byte(ssdpSearch),
		nil,
		[]byte("HTTP/1.1"),
		[]byte("HTTP/1.1 abc OK\r\n\r\n"),
		fixture(t, "ssdp_reply.txt")[:20],
	} {
		parseSSDP(cam, data, out)
	}
	if len(out) != 0 {
		t.Errorf("recorded: %+v", out[cam])
	}
}

func TestFixtureParseSSDPRepeatedReplies(t *testing.T) {
	cam := netip.MustParseAddr("192.168.1.64")
	out := map[netip.Addr]*SSDPInfo{}
	parseSSDP(cam, fixture(t, "ssdp_reply.txt"), out)
	first := out[cam].Server
	parseSSDP(cam, fixture(t, "ssdp_reply.txt"), out)
	if len(out[cam].Types) != 1 || len(out[cam].locations) != 1 {
		t.Errorf("duplicate reply recorded twice: %+v", out[cam])
	}

	// A device flooding distinct replies must not grow the record without bound.
	for i := range 1000 {
		n := strings.Repeat("x", i%500+1)
		parseSSDP(cam, []byte("HTTP/1.1 200 OK\r\nSERVER: other\r\nST: urn:"+n+
			"\r\nLOCATION: http://192.168.1.64/"+n+"\r\n\r\n"), out)
	}
	got := out[cam]
	if got.Server != first {
		t.Errorf("server replaced by a later reply: %q", got.Server)
	}
	if len(got.Types) > 100 || len(got.locations) > 100 {
		t.Errorf("unbounded: %d types, %d locations", len(got.Types), len(got.locations))
	}
	for _, s := range got.Types {
		fixtureShowable(t, "type", s)
	}
}
