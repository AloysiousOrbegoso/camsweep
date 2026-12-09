package report

import (
	"bytes"
	"encoding/json"
	"net"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/AloysiousOrbegoso/camsweep/internal/discover"
	"github.com/AloysiousOrbegoso/camsweep/internal/netinfo"
	"github.com/AloysiousOrbegoso/camsweep/internal/oui"
	"github.com/AloysiousOrbegoso/camsweep/internal/probe"
	"github.com/AloysiousOrbegoso/camsweep/internal/scan"
)

func sample(devices ...scan.Device) Result {
	info := &netinfo.Info{
		Interface: "wlan0",
		MAC:       net.HardwareAddr{0, 0xaa, 0, 0, 0, 0x14},
		Addr:      netip.MustParseAddr("192.168.1.20"),
		Prefix:    netip.MustParsePrefix("192.168.1.0/24"),
		Gateway:   netip.MustParseAddr("192.168.1.1"),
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

func TestTextShowsEvidenceNotVerdicts(t *testing.T) {
	out := text(t, sample(router, self, phone, camera))
	for _, s := range []string{
		"Found 2 other devices",
		"private (randomized) address",
		"Example Vision Co.",
		"front-cam.local",
		"554 (RTSP video stream)",
		`title "IPCAM"`,
		"port 554 answered (status 200)",
		"announced itself as an ONVIF network video device",
		`Example Vision, EX-CAM-100, "Example IP Camera"`,
		"_rtsp._tcp",
		"does not yet judge",
	} {
		if !strings.Contains(out, s) {
			t.Errorf("text output missing %q:\n%s", s, out)
		}
	}
	for _, s := range []string{"Likely camera", "is a camera"} {
		if strings.Contains(out, s) {
			t.Errorf("text output must not give verdicts yet, found %q", s)
		}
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
	if len(got.Devices) != 4 || got.Devices[0].Role != RoleRouter || got.Devices[1].Role != RoleSelf ||
		!got.Devices[2].RandomizedMAC || got.Network.Gateway != "192.168.1.1" || got.Addresses != 254 {
		t.Errorf("unexpected JSON:\n%s", buf.String())
	}
	cam := got.Devices[3]
	if cam.VendorCategory != oui.Strong || cam.ONVIF == nil || !cam.ONVIF.VideoTransmitter ||
		len(cam.OpenPorts) != 2 || cam.OpenPorts[1].Label != "RTSP video stream" || cam.UPnP == nil {
		t.Errorf("camera JSON incomplete: %+v", cam)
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
