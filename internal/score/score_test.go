package score

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/AloysiousOrbegoso/camsweep/internal/discover"
	"github.com/AloysiousOrbegoso/camsweep/internal/oui"
	"github.com/AloysiousOrbegoso/camsweep/internal/probe"
)

func ports(n ...int) []probe.PortSpec {
	out := make([]probe.PortSpec, len(n))
	for i, p := range n {
		out[i] = probe.PortSpec{Port: p, Proto: probe.ProtoTCP}
	}
	return out
}

// One made-up fixture per device type.
func TestEvaluateDeviceTypes(t *testing.T) {
	tests := []struct {
		name    string
		in      Input
		score   int
		band    string
		reasons []int // points, in order
	}{
		{
			name: "Hikvision camera",
			in: Input{
				Vendor:    oui.Vendor{Org: "Hangzhou Hikvision", Brand: "Hikvision", Category: oui.Strong},
				OpenPorts: ports(80, 554),
				HTTP:      []probe.HTTPInfo{{Port: 80, Title: "IP Camera", Server: "App-webs/"}},
				RTSP:      []probe.RTSPInfo{{Port: 554, Status: 200}},
				ONVIF:     &discover.ONVIFInfo{VideoTransmitter: true},
			},
			score: 100, band: BandLikely, reasons: []int{70, 45, 35, 40},
		},
		{
			name: "Tuya camera",
			in: Input{
				Vendor:    oui.Vendor{Org: "Tuya Smart Inc.", Brand: "Tuya", Category: oui.Medium},
				OpenPorts: ports(6668),
			},
			score: 25, band: BandWorth, reasons: []int{15, 10},
		},
		{
			name: "printer",
			in: Input{
				OpenPorts: ports(80, 443),
				HTTP:      []probe.HTTPInfo{{Port: 80, Title: "Printer status"}},
				MDNS:      &discover.MDNSInfo{Services: []string{"_ipp._tcp", "_printer._tcp"}},
			},
			score: 0, band: BandUnlikely, reasons: []int{-30},
		},
		{
			name: "Chromecast",
			in: Input{
				OpenPorts: ports(8443),
				MDNS:      &discover.MDNSInfo{Services: []string{"_googlecast._tcp"}, TXT: []string{"md=Chromecast"}},
			},
			score: 0, band: BandUnlikely, reasons: []int{-30},
		},
		{
			name: "router",
			in: Input{
				IsGateway: true,
				OpenPorts: ports(80, 443),
				HTTP:      []probe.HTTPInfo{{Port: 80, Title: "Router login"}},
			},
			score: 0, band: BandUnlikely, reasons: []int{-50},
		},
		{
			name:  "phone",
			in:    Input{Vendor: oui.Vendor{Randomized: true}},
			score: 0, band: BandUnlikely, reasons: []int{-20},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := Evaluate(tt.in)
			if v.Score != tt.score || v.Band != tt.band {
				t.Errorf("score = %d %q, want %d %q", v.Score, v.Band, tt.score, tt.band)
			}
			var got []int
			for _, r := range v.Reasons {
				got = append(got, r.Points)
				if r.Text == "" {
					t.Error("a rule applied without a reason")
				}
			}
			if len(got) != len(tt.reasons) {
				t.Fatalf("reasons = %+v, want points %v", v.Reasons, tt.reasons)
			}
			for i := range got {
				if got[i] != tt.reasons[i] {
					t.Errorf("reason %d = %+v, want %d points", i, v.Reasons[i], tt.reasons[i])
				}
			}
		})
	}
}

func TestEvaluateSingleRules(t *testing.T) {
	tests := []struct {
		name  string
		in    Input
		score int
	}{
		{"nothing observed", Input{}, 0},
		{"ONVIF without video transmitter", Input{ONVIF: &discover.ONVIFInfo{}}, 0},
		{"camera ports count once", Input{OpenPorts: ports(8899, 34567, 37777)}, 35},
		{"RTMP", Input{OpenPorts: ports(1935)}, 15},
		{"low vendor", Input{Vendor: oui.Vendor{Org: "x", Category: oui.Low}}, 0},
		{"keyword in mDNS name", Input{MDNS: &discover.MDNSInfo{Hostnames: []string{"front-cam.local"}}}, 35},
		{"keyword in mDNS service", Input{MDNS: &discover.MDNSInfo{Services: []string{"_rtsp._tcp"}}}, 35},
		{"keyword in UPnP model", Input{SSDP: &discover.SSDPInfo{Devices: []discover.UPnPDevice{{ModelName: "Smart Life 2"}}}}, 35},
		{"keyword in login prompt", Input{HTTP: []probe.HTTPInfo{{Realm: "DVR"}}}, 35},
		{"keyword only as a whole word", Input{HTTP: []probe.HTTPInfo{{Title: "Cambridge scampi"}}}, 0},
		{"TV over UPnP", Input{
			OpenPorts: ports(34567),
			SSDP:      &discover.SSDPInfo{Types: []string{"urn:schemas-upnp-org:device:MediaRenderer:1"}},
		}, 5},
	}
	for _, tt := range tests {
		if v := Evaluate(tt.in); v.Score != tt.score {
			t.Errorf("%s: score = %d (%+v), want %d", tt.name, v.Score, v.Reasons, tt.score)
		}
	}
}

func TestBand(t *testing.T) {
	for score, want := range map[int]string{
		0: BandUnlikely, 24: BandUnlikely, 25: BandWorth, 59: BandWorth, 60: BandLikely, 100: BandLikely,
	} {
		if got := Band(score); got != want {
			t.Errorf("Band(%d) = %q, want %q", score, got, want)
		}
	}
}

func TestReasonsEmptyIsArray(t *testing.T) {
	b, err := json.Marshal(Evaluate(Input{}))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"reasons":[]`) {
		t.Errorf("got %s", b)
	}
}

func TestReasonEscapesDeviceText(t *testing.T) {
	v := Evaluate(Input{HTTP: []probe.HTTPInfo{{Title: "camera\x1b[2J" + strings.Repeat("a", 500)}}})
	if len(v.Reasons) != 1 {
		t.Fatalf("reasons = %+v", v.Reasons)
	}
	if text := v.Reasons[0].Text; strings.ContainsRune(text, '\x1b') || len(text) > 200 {
		t.Errorf("unsafe or long reason: %q", text)
	}
}
