package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/AloysiousOrbegoso/camsweep/internal/wifi"
)

func TestWriteHTMLEscapesAndLoadsNothing(t *testing.T) {
	r := sample(router, self, camera)
	nearby := &wifi.Result{ScannedAt: time.Unix(0, 0), Networks: []wifi.Network{{
		SSID:  `<img src=//evil.example/x onerror=alert(1)>`,
		Flags: []wifi.Flag{{Code: "x", Reason: "<script>alert(2)</script>"}},
	}}}
	var b bytes.Buffer
	if err := WriteHTML(&b, &r, nearby); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	for _, bad := range []string{"<img", "<script", "<link"} {
		if strings.Contains(out, bad) {
			t.Errorf("report contains %q", bad)
		}
	}
	for _, want := range []string{"Network devices", "192.168.1.64", "Likely camera", "Nearby Wi-Fi networks",
		"&lt;img", "&lt;script&gt;", "default-src 'none'"} {
		if !strings.Contains(out, want) {
			t.Errorf("report is missing %q", want)
		}
	}
}

func TestWriteHTMLWithOneScan(t *testing.T) {
	var b bytes.Buffer
	if err := WriteHTML(&b, nil, &wifi.Result{}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "Network devices") {
		t.Error("report has a section for a scan that did not run")
	}
	b.Reset()
	r := sample(router, self)
	if err := WriteHTML(&b, &r, nil); err != nil {
		t.Fatal(err)
	}
	if out := b.String(); !strings.Contains(out, "Important:") || strings.Contains(out, "Nearby Wi-Fi networks</h2>") {
		t.Errorf("unexpected report:\n%s", out)
	}
}

func TestNewViewListsAreArrays(t *testing.T) {
	r := sample(router, self, camera)
	b, err := json.Marshal(NewView(&r, &wifi.Result{}))
	if err != nil {
		t.Fatal(err)
	}
	// The app's screens loop over these, so none may be null.
	for _, bad := range []string{`"devices":null`, `"reasons":null`, `"facts":null`, `"notes":null`,
		`"networks":null`, `"notices":null`, `"summary":null`} {
		if strings.Contains(string(b), bad) {
			t.Errorf("view has %s", bad)
		}
	}
	v := NewView(&r, nil)
	if v.Network.Flagged != 1 || v.Wifi != nil {
		t.Errorf("flagged %d, wifi %v", v.Network.Flagged, v.Wifi)
	}
}
