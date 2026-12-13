package report

import (
	"strings"
	"testing"

	"github.com/AloysiousOrbegoso/camsweep/internal/wifi"
)

func wifiText(t *testing.T, r wifi.Result) string {
	t.Helper()
	var b strings.Builder
	if err := WriteWifiText(&b, r); err != nil {
		t.Fatal(err)
	}
	// Join wrapped lines so phrases can be searched for.
	return strings.Join(strings.Fields(b.String()), " ")
}

func TestWifiTextNeverClaimsAllClear(t *testing.T) {
	for name, tc := range map[string]struct {
		r    wifi.Result
		want string
	}{
		"nothing seen":    {wifi.Result{}, "does not mean there are none"},
		"nothing flagged": {wifi.Result{Networks: []wifi.Network{{SSID: "Home", BSSID: "02:00:00:00:00:01"}}}, "could see"},
	} {
		out := wifiText(t, tc.r)
		if strings.Contains(strings.ToLower(out), "no camera") {
			t.Errorf("%s: claims there are no cameras: %s", name, out)
		}
		if !strings.Contains(out, tc.want) {
			t.Errorf("%s: %q is missing from %s", name, tc.want, out)
		}
	}
}

func TestWifiTextShowsFlagsAndEstimates(t *testing.T) {
	out := wifiText(t, wifi.Result{
		Notices: []string{"a notice"},
		Networks: []wifi.Network{
			{
				SSID: "IPC-1234", BSSID: "02:00:00:00:00:02", SignalDBm: -45, SignalEstimated: true,
				Channel: 6, Band: wifi.Band24, Security: wifi.Open,
				Flags: []wifi.Flag{{Code: wifi.FlagName, Reason: "The name is used by cameras."}},
			},
			{Hidden: true, SignalDBm: -70},
		},
	})
	for _, want := range []string{
		"a notice", `"IPC-1234"`, "signal about -45 dBm", "channel 6", "! The name is used by cameras.",
		"(hidden name)", "signal -70 dBm", "Networks seen: 2. Flagged: 1.",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("%q is missing from %s", want, out)
		}
	}
}
