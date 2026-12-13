package report

import (
	"bytes"
	"encoding/json"
	"net"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/AloysiousOrbegoso/camsweep/internal/discover"
	"github.com/AloysiousOrbegoso/camsweep/internal/netinfo"
	"github.com/AloysiousOrbegoso/camsweep/internal/oui"
	"github.com/AloysiousOrbegoso/camsweep/internal/probe"
	"github.com/AloysiousOrbegoso/camsweep/internal/scan"
	"github.com/AloysiousOrbegoso/camsweep/internal/score"
)

func sample(devices ...scan.Device) Result {
	info := &netinfo.Info{
		Interface: "wlan0",
		MAC:       net.HardwareAddr{0, 0xaa, 0, 0, 0, 0x14},
		Addr:      netip.MustParseAddr("192.168.1.20"),
		Prefix:    netip.MustParsePrefix("192.168.1.0/24"),
		Gateway:   netip.MustParseAddr("192.168.1.1"),
	}
	devices = slices.Clone(devices)
	for i, d := range devices { // score them as scan.Run does
		if d.IsSelf {
			continue
		}
		v := score.Evaluate(score.Input{IsGateway: d.IsGateway, Vendor: d.Vendor, OpenPorts: d.OpenPorts,
			HTTP: d.HTTP, RTSP: d.RTSP, MDNS: d.MDNS, SSDP: d.SSDP, ONVIF: d.ONVIF})
		devices[i].Score = &v
	}
	return Build("test", &scan.Result{
		Info:     info,
		Plan:     netinfo.Plan{Ranges: []netip.Prefix{info.Prefix}},
		Devices:  devices,
		Warnings: []string{"a warning"},
		Started:  time.Unix(0, 0),
		Elapsed:  9 * time.Second,
	})
}

var (
	router = scan.Device{Host: discover.Host{IP: netip.MustParseAddr("192.168.1.1"),
		MAC: net.HardwareAddr{0, 0x11, 0x22, 0x33, 0x44, 1}, IsGateway: true, InTable: true}}
	self = scan.Device{Host: discover.Host{IP: netip.MustParseAddr("192.168.1.20"),
		MAC: net.HardwareAddr{0, 0xaa, 0, 0, 0, 0x14}, IsSelf: true}}
	phone = scan.Device{Host: discover.Host{IP: netip.MustParseAddr("192.168.1.25"),
		MAC: net.HardwareAddr{0xda, 0xa1, 0x19, 0, 0, 1}, InTable: true},
		Vendor: oui.Vendor{Randomized: true}}
	camera = scan.Device{
		Host: discover.Host{IP: netip.MustParseAddr("192.168.1.64"),
			MAC: net.HardwareAddr{0, 0xbb, 0, 0, 0, 0x40}, InTable: true, Answered: true,
			ONVIF: &discover.ONVIFInfo{VideoTransmitter: true},
			SSDP: &discover.SSDPInfo{Devices: []discover.UPnPDevice{
				{Manufacturer: "Example Vision", ModelName: "EX-CAM-100", FriendlyName: "Example IP Camera"}}},
			MDNS: &discover.MDNSInfo{Hostnames: []string{"front-cam.local"}, Services: []string{"_rtsp._tcp"}}},
		Vendor:    oui.Vendor{Org: "Example Vision Co.", Brand: "Example", Category: oui.Strong},
		OpenPorts: []probe.PortSpec{{Port: 80, Label: "web page"}, {Port: 554, Label: "RTSP video stream"}},
		HTTP:      []probe.HTTPInfo{{Port: 80, Status: 200, Title: "IPCAM", Server: "Boa"}},
		RTSP:      []probe.RTSPInfo{{Port: 554, Status: 200, Server: "Rtsp Server/3.0"}},
	}
)

func text(t *testing.T, r Result) string {
	t.Helper()
	var buf bytes.Buffer
	if err := WriteText(&buf, r); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestTextNothingFoundIsHonest(t *testing.T) {
	out := text(t, sample(router, self))
	for _, s := range []string{
		"No other devices answered on the parts of the network we could see",
		"router", "this computer", "Note: a warning", "254 addresses",
	} {
		if !strings.Contains(out, s) {
			t.Errorf("text output missing %q:\n%s", s, out)
		}
	}
}

func TestTextShowsScoreReasonsAndEvidence(t *testing.T) {
	out := text(t, sample(router, self, phone, camera))
	for _, s := range []string{
		"Found 2 other devices",
		"Likely camera: 1. Worth checking: 0.",
		"Likely camera (score 100 of 100)",
		"+70  ",
		"Unlikely (score 0 of 100)",
		"-20  ",
		"private (randomized) address",
		"Example Vision Co.",
		"front-cam.local",
		"554 (RTSP video stream)",
		`title "IPCAM"`,
		"port 554 answered (status 200)",
		"announced itself as an ONVIF network video device",
		`Example Vision, EX-CAM-100, "Example IP Camera"`,
		"_rtsp._tcp",
	} {
		if !strings.Contains(out, s) {
			t.Errorf("text output missing %q:\n%s", s, out)
		}
	}
	if strings.Contains(out, "IMPORTANT") {
		t.Errorf("no isolation notice expected:\n%s", out)
	}
	if cam, ph := strings.Index(out, "192.168.1.64"), strings.Index(out, "192.168.1.25"); cam > ph {
		t.Errorf("camera should be listed before the phone:\n%s", out)
	}
}

func TestTextNeverClaimsAllClear(t *testing.T) {
	for name, r := range map[string]Result{
		"isolated":     sample(router, self),
		"all unlikely": sample(router, self, phone),
		"empty":        sample(),
	} {
		out := strings.Join(strings.Fields(strings.ToLower(text(t, r))), " ")
		if !strings.Contains(out, "parts of the network we could see") {
			t.Errorf("%s: result not limited to what was seen: %s", name, out)
		}
		for _, s := range []string{"no cameras", "safe", "all clear"} {
			if strings.Contains(out, s) {
				t.Errorf("%s: output must not say %q: %s", name, s, out)
			}
		}
	}
}

func TestCoverage(t *testing.T) {
	isolated := sample(router, self)
	if !isolated.Coverage.IsolationSuspected {
		t.Fatal("only router and this computer: isolation should be suspected")
	}
	out := text(t, isolated)
	at, list := strings.Index(out, "IMPORTANT:"), strings.Index(out, "192.168.1.1  ")
	if at < 0 || at > list {
		t.Errorf("notice should come before the devices:\n%s", out)
	}
	for _, s := range []string{"guest or client isolation", "Wi-Fi", "check the room"} {
		if !strings.Contains(strings.Join(strings.Fields(out), " "), s) {
			t.Errorf("notice missing %q:\n%s", s, out)
		}
	}
	// A device only the neighbor table knows about still proves visibility.
	if c := sample(router, self, phone).Coverage; c.IsolationSuspected || c.Notice != "" {
		t.Errorf("unexpected coverage notice: %+v", c)
	}
}

func TestJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteJSON(&buf, sample(router, self, phone, camera)); err != nil {
		t.Fatal(err)
	}
	var got Result
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	var order []string
	for _, d := range got.Devices {
		order = append(order, d.IP)
	}
	// By score (camera 100, then router and phone tied at 0), this computer last.
	want := []string{"192.168.1.64", "192.168.1.1", "192.168.1.25", "192.168.1.20"}
	if !slices.Equal(order, want) || got.Network.Gateway != "192.168.1.1" || got.Addresses != 254 {
		t.Fatalf("order %v, want %v:\n%s", order, want, buf.String())
	}
	cam := got.Devices[0]
	if cam.VendorCategory != oui.Strong || cam.ONVIF == nil || !cam.ONVIF.VideoTransmitter ||
		len(cam.OpenPorts) != 2 || cam.OpenPorts[1].Label != "RTSP video stream" || cam.UPnP == nil {
		t.Errorf("camera JSON incomplete: %+v", cam)
	}
	if cam.Verdict == nil || cam.Score != 100 || cam.Band != score.BandLikely || len(cam.Reasons) == 0 {
		t.Errorf("camera verdict = %+v", cam.Verdict)
	}
	if !got.Devices[2].RandomizedMAC || got.Devices[3].Verdict != nil {
		t.Errorf("phone should be randomized and this computer unscored:\n%s", buf.String())
	}
	for _, s := range []string{`"score": 100`, `"band": "Likely camera"`, `"reasons": [`, `"isolation_suspected": false`} {
		if !strings.Contains(buf.String(), s) {
			t.Errorf("JSON missing %q:\n%s", s, buf.String())
		}
	}
}

func TestJSONEmptyDevicesIsArray(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteJSON(&buf, sample()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `"devices": []`) {
		t.Errorf("devices should be [] not null:\n%s", buf.String())
	}
}
