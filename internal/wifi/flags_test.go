package wifi

import (
	"strings"
	"testing"

	"github.com/AloysiousOrbegoso/camsweep/internal/oui"
)

func analyzer(t *testing.T) *Analyzer {
	t.Helper()
	db, err := oui.ParseRegistry(strings.NewReader("prefix,organization\n"))
	if err != nil {
		t.Fatal(err)
	}
	a, err := NewAnalyzer(db)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func codes(n Network) string {
	var c []string
	for _, f := range n.Flags {
		c = append(c, f.Code)
	}
	return strings.Join(c, ",")
}

func TestNamePatterns(t *testing.T) {
	a := analyzer(t)
	match := []string{
		"GW_AP_123456", "Blink-AB12", "BLINK-1234", "SmartLife-A1B2", "SMARTLIFE-1234",
	}
	for _, name := range match {
		if got := codes(a.Analyze([]Network{{SSID: name}})[0]); got != FlagName {
			t.Errorf("%q: flags %q, want %q", name, got, FlagName)
		}
	}
	for _, name := range []string{
		"", "XMAS_Party", "MVP-Guest", "MV Guest", "CAMPUS-WiFi", "Camelot", "cam-house", "IPCorp",
		"Ringwood", "Ring-Home", "Blink-182 fans", "Arlos Cafe", "Espresso_Bar", "Hike-Lodge",
		"Smartlifestyle", "MyHome-5G", "Hikmat_Home", "Arlo's WiFi", "Wyze Guest", "CAMPUS-WIFI",
		"ESP_Home", "SmartLife-Lounge", "SmartLife-A1B2C", "Tuya-1234", "MV12345678", "IPC-1234", "Ring-d644c6",
	} {
		if got := codes(a.Analyze([]Network{{SSID: name}})[0]); got != "" {
			t.Errorf("%q: flags %q, want none", name, got)
		}
	}
}

func TestSignalAndRouterFlags(t *testing.T) {
	a := analyzer(t)
	home := Network{SSID: "Home", BSSID: "00:11:22:33:44:50", SignalDBm: -40, Security: Open, Connected: true}
	for _, tc := range []struct {
		name string
		n    Network
		want string
	}{
		{"open and close", Network{SSID: "free", Security: Open, SignalDBm: -45}, FlagOpen},
		{"open at threshold, measured", Network{SSID: "free", Security: Open, SignalDBm: -50}, ""},
		{"open at threshold, estimated", Network{SSID: "free", Security: Open, SignalDBm: -50, SignalEstimated: true}, FlagOpen},
		{"open far away", Network{SSID: "free", Security: Open, SignalDBm: -70}, ""},
		{"unknown security", Network{SSID: "free", SignalDBm: -30}, ""},
		{"second access point of own network", Network{SSID: "Home", BSSID: "00:11:22:33:44:51", Security: Open, SignalDBm: -40}, ""},
		{"hidden and close", Network{Hidden: true, SignalDBm: -45}, FlagHidden},
		{"hidden far away", Network{Hidden: true, SignalDBm: -80}, ""},
		{"same router", Network{SSID: "Home-IoT", BSSID: "02:11:22:33:44:57", SignalDBm: -55}, FlagSameRouter},
		{"same router, weak", Network{SSID: "Home-IoT", BSSID: "00:11:22:33:44:57", SignalDBm: -80}, ""},
		{"other router", Network{SSID: "Next door", BSSID: "00:11:22:33:45:50", SignalDBm: -55}, ""},
	} {
		var got string
		for _, n := range a.Analyze([]Network{home, tc.n}) {
			if n.Connected {
				if len(n.Flags) != 0 {
					t.Errorf("%s: own network flagged %q", tc.name, codes(n))
				}
				continue
			}
			got = codes(n)
		}
		if got != tc.want {
			t.Errorf("%s: flags %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestVendorFlagAndOrder(t *testing.T) {
	db, err := oui.Load()
	if err != nil {
		t.Fatal(err)
	}
	a, err := NewAnalyzer(db)
	if err != nil {
		t.Fatal(err)
	}
	// 44:19:B6 is registered to Hikvision.
	got := a.Analyze([]Network{
		{SSID: "loud", BSSID: "00:00:00:00:00:01", SignalDBm: -20},
		{SSID: "unknown signal"},
		{SSID: "cam", BSSID: "44:19:b6:00:00:01", SignalDBm: -80},
	})
	if got[0].SSID != "cam" || codes(got[0]) != FlagVendor || got[0].Vendor == "" {
		t.Errorf("first = %+v, want the flagged Hikvision network", got[0])
	}
	if got[2].SSID != "unknown signal" {
		t.Errorf("last = %q, want the network with unknown signal", got[2].SSID)
	}
}

func TestCleanSSID(t *testing.T) {
	if got := cleanSSID("a\x1b[2Jb\u202ec\x00\x00"); got != "a�[2Jb�c" {
		t.Errorf("cleanSSID = %q", got)
	}
}

func TestSignalAndFrequency(t *testing.T) {
	if got := percentToDBm(85); got != -57 {
		t.Errorf("percentToDBm(85) = %d", got)
	}
	for mhz, want := range map[int]int{2412: 1, 2484: 14, 5180: 36, 5955: 1} {
		if got := channelFromMHz(mhz); got != want {
			t.Errorf("channelFromMHz(%d) = %d, want %d", mhz, got, want)
		}
	}
}
