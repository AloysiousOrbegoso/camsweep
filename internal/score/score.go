package score

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/AloysiousOrbegoso/camsweep/internal/discover"
	"github.com/AloysiousOrbegoso/camsweep/internal/oui"
	"github.com/AloysiousOrbegoso/camsweep/internal/probe"
)

// Points added or removed by each rule. Every rule applies at most once per
// device. These are first guesses, meant to be tuned against real hardware.
const (
	pointsONVIF         = 70
	pointsRTSP          = 45
	pointsStrongVendor  = 40
	pointsKeyword       = 35
	pointsCameraPort    = 35
	pointsMediumVendor  = 15
	pointsRTMP          = 15
	pointsTuya          = 10
	pointsRandomizedMAC = -20
	pointsOtherKind     = -30
	pointsGateway       = -50
)

// Bands, from least to most camera-like.
const (
	BandUnlikely = "Unlikely"       // 0-24
	BandWorth    = "Worth checking" // 25-59
	BandLikely   = "Likely camera"  // 60-100
)

const (
	worthFrom  = 25
	likelyFrom = 60
)

// Reason is one rule that applied, in plain language.
type Reason struct {
	Points int    `json:"points"`
	Text   string `json:"text"`
}

// Verdict is the score of one device and every rule that led to it. It is a
// hint about where to look, never proof either way.
type Verdict struct {
	Score   int      `json:"score"` // 0-100
	Band    string   `json:"band"`
	Reasons []Reason `json:"reasons"`
}

// Input is what was observed about one device.
type Input struct {
	IsGateway bool
	Vendor    oui.Vendor
	OpenPorts []probe.PortSpec
	HTTP      []probe.HTTPInfo
	RTSP      []probe.RTSPInfo
	MDNS      *discover.MDNSInfo
	SSDP      *discover.SSDPInfo
	ONVIF     *discover.ONVIFInfo
}

// Evaluate scores one device.
func Evaluate(in Input) Verdict {
	reasons := []Reason{}
	add := func(points int, format string, args ...any) {
		reasons = append(reasons, Reason{Points: points, Text: fmt.Sprintf(format, args...)})
	}

	if in.ONVIF != nil && in.ONVIF.VideoTransmitter {
		add(pointsONVIF, "announces itself as a network video transmitter (ONVIF, the standard network cameras use)")
	}
	if len(in.RTSP) > 0 {
		ports := make([]int, len(in.RTSP))
		for i, r := range in.RTSP {
			ports[i] = r.Port
		}
		add(pointsRTSP, "answers video streaming (RTSP) requests on %s", portList(ports))
	}
	if word, where, text, ok := cameraWord(in); ok {
		add(pointsKeyword, "uses the camera-related word %q in its %s: %s", word, where, excerpt(text))
	}
	switch in.Vendor.Category {
	case oui.Strong:
		add(pointsStrongVendor, "network hardware made by %s, a company known for cameras", vendorName(in.Vendor))
	case oui.Medium:
		add(pointsMediumVendor, "network hardware made by %s, whose parts are used in some cameras and many other gadgets", vendorName(in.Vendor))
	}
	if ports := openAmong(in.OpenPorts, 37777, 34567, 8899); len(ports) > 0 {
		add(pointsCameraPort, "has %s open, used by camera and video recorder software", portList(ports))
	}
	if len(openAmong(in.OpenPorts, 1935)) > 0 {
		add(pointsRTMP, "has port 1935 open, used for live video (RTMP)")
	}
	if len(openAmong(in.OpenPorts, 6668)) > 0 {
		add(pointsTuya, "has port 6668 open, used by Tuya smart-home devices, which include some cameras")
	}
	if in.IsGateway {
		add(pointsGateway, "is this network's router")
	}
	if kind, ok := otherKind(in.MDNS, in.SSDP); ok {
		add(pointsOtherKind, "says it is %s", kind)
	}
	if in.Vendor.Randomized {
		add(pointsRandomizedMAC, "uses a private (randomized) hardware address, as phones and laptops usually do")
	}

	total := 0
	for _, r := range reasons {
		total += r.Points
	}
	total = min(max(total, 0), 100)
	return Verdict{Score: total, Band: Band(total), Reasons: reasons}
}

// Band names the range a score falls in.
func Band(score int) string {
	switch {
	case score >= likelyFrom:
		return BandLikely
	case score >= worthFrom:
		return BandWorth
	}
	return BandUnlikely
}

// keywords are matched as whole words, more specific ones first.
var keywords = compile(
	"hikvision", "dahua", "xmeye", "v380", "yoosee", "icsee", "cloudedge", "smart life",
	"ip camera", "ipcam", "webcam", "digitalsecuritycamera", "camera", "onvif", "nvr", "dvr", "rtsp", "cam",
)

type keyword struct {
	word string
	re   *regexp.Regexp
}

func compile(words ...string) []keyword {
	out := make([]keyword, len(words))
	for i, w := range words {
		out[i] = keyword{w, regexp.MustCompile(`(?i)(^|[^\pL\pN])` + regexp.QuoteMeta(w) + `($|[^\pL\pN])`)}
	}
	return out
}

// cameraWord looks for a camera word in what the device said over UPnP, mDNS
// and HTTP, and reports the word, the kind of text and the text itself.
func cameraWord(in Input) (word, where, text string, ok bool) {
	type field struct{ where, text string }
	var fields []field
	add := func(where string, texts ...string) {
		for _, t := range texts {
			if t != "" {
				fields = append(fields, field{where, t})
			}
		}
	}
	for _, h := range in.HTTP {
		add("web page title", h.Title)
		add("web login prompt", h.Realm)
		add("web server name", h.Server)
	}
	if s := in.SSDP; s != nil {
		for _, d := range s.Devices {
			add("UPnP description", d.FriendlyName, d.Manufacturer, d.ModelName, d.ModelNumber, d.Description, d.DeviceType)
		}
		add("UPnP announcement", s.Server)
		add("UPnP announcement", s.Types...)
	}
	if m := in.MDNS; m != nil {
		add("Bonjour (mDNS) name", m.Hostnames...)
		add("Bonjour (mDNS) name", m.Instances...)
		add("Bonjour (mDNS) service", m.Services...)
		add("Bonjour (mDNS) details", m.TXT...)
	}
	for _, k := range keywords {
		for _, f := range fields {
			if k.re.MatchString(f.text) {
				return k.word, f.where, f.text, true
			}
		}
	}
	return "", "", "", false
}

// Device types that are clearly something other than a camera. Signals that
// cameras may also send, such as a media server or HomeKit, are left out.
var (
	otherServices = []struct{ service, kind string }{
		{"_printer._tcp", "a printer"},
		{"_ipp._tcp", "a printer"},
		{"_ipps._tcp", "a printer"},
		{"_pdl-datastream._tcp", "a printer"},
		{"_googlecast._tcp", "a Chromecast or other Cast device (TV or speaker)"},
		{"_airplay._tcp", "an AirPlay TV or speaker"},
		{"_raop._tcp", "an AirPlay TV or speaker"},
		{"_spotify-connect._tcp", "a speaker or media player"},
		{"_sonos._tcp", "a speaker"},
		{"_smb._tcp", "a computer or file storage (file sharing)"},
		{"_afpovertcp._tcp", "a computer or file storage (file sharing)"},
		{"_companion-link._tcp", "a phone, tablet or computer"},
		{"_apple-mobdev2._tcp", "a phone or tablet"},
	}
	otherUPnP = []struct{ part, kind string }{
		{":device:printer:", "a printer"},
		{":device:mediarenderer:", "a TV or speaker (media player)"},
		{":device:tvdevice:", "a TV"},
		{":device:dial:", "a TV or streaming player"},
		{":device:zoneplayer:", "a speaker"},
	}
)

func otherKind(m *discover.MDNSInfo, s *discover.SSDPInfo) (string, bool) {
	if m != nil {
		for _, o := range otherServices {
			if slices.ContainsFunc(m.Services, func(v string) bool { return strings.EqualFold(v, o.service) }) {
				return o.kind, true
			}
		}
	}
	if s != nil {
		types := slices.Clone(s.Types)
		for _, d := range s.Devices {
			types = append(types, d.DeviceType)
		}
		for _, o := range otherUPnP {
			if slices.ContainsFunc(types, func(v string) bool { return strings.Contains(strings.ToLower(v), o.part) }) {
				return o.kind, true
			}
		}
	}
	return "", false
}

func openAmong(open []probe.PortSpec, want ...int) []int {
	var out []int
	for _, p := range open {
		if slices.Contains(want, p.Port) {
			out = append(out, p.Port)
		}
	}
	return out
}

func portList(ports []int) string {
	parts := make([]string, len(ports))
	for i, p := range ports {
		parts[i] = strconv.Itoa(p)
	}
	if len(parts) == 1 {
		return "port " + parts[0]
	}
	return "ports " + strings.Join(parts, ", ")
}

func vendorName(v oui.Vendor) string {
	if v.Brand != "" {
		return v.Brand
	}
	return strconv.Quote(v.Org)
}

// excerpt quotes text that came from the network, escaping anything that could
// disturb a terminal and cutting it short.
func excerpt(s string) string {
	const limit = 60
	if r := []rune(s); len(r) > limit {
		return strconv.Quote(string(r[:limit])) + "..."
	}
	return strconv.Quote(s)
}
