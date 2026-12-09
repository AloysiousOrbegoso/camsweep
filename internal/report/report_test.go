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
)

func sample(hosts ...discover.Host) Result {
	info := &netinfo.Info{
		Interface: "wlan0",
		MAC:       net.HardwareAddr{0, 0xaa, 0, 0, 0, 0x14},
		Addr:      netip.MustParseAddr("192.168.1.20"),
		Prefix:    netip.MustParsePrefix("192.168.1.0/24"),
		Gateway:   netip.MustParseAddr("192.168.1.1"),
	}
	plan := netinfo.Plan{Ranges: []netip.Prefix{info.Prefix}}
	res := discover.Result{Hosts: hosts, Warnings: []string{"a warning"}}
	return Build("test", time.Unix(0, 0), 9*time.Second, info, plan, res)
}

var (
	router = discover.Host{IP: netip.MustParseAddr("192.168.1.1"), MAC: net.HardwareAddr{0, 0x11, 0x22, 0x33, 0x44, 1}, IsGateway: true, InTable: true}
	self   = discover.Host{IP: netip.MustParseAddr("192.168.1.20"), MAC: net.HardwareAddr{0, 0xaa, 0, 0, 0, 0x14}, IsSelf: true}
	other  = discover.Host{IP: netip.MustParseAddr("192.168.1.30"), Answered: true}
)

func TestTextNothingFoundIsHonest(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteText(&buf, sample(router, self)); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "No other devices answered on the parts of the network we could see") {
		t.Errorf("missing honest nothing-found wording:\n%s", out)
	}
	for _, s := range []string{"router", "this computer", "Note: a warning", "254 addresses"} {
		if !strings.Contains(out, s) {
			t.Errorf("text output missing %q:\n%s", s, out)
		}
	}
}

func TestTextListsDevices(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteText(&buf, sample(router, self, other)); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "Found 1 other device") || !strings.Contains(out, "192.168.1.30") || !strings.Contains(out, "unknown") {
		t.Errorf("unexpected output:\n%s", out)
	}
}

func TestJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteJSON(&buf, sample(router, self, other)); err != nil {
		t.Fatal(err)
	}
	var got Result
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Devices) != 3 || got.Devices[0].Role != RoleRouter || got.Devices[0].MAC != "00:11:22:33:44:01" ||
		got.Devices[1].Role != RoleSelf || got.Network.Gateway != "192.168.1.1" || got.Addresses != 254 {
		t.Errorf("unexpected JSON:\n%s", buf.String())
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
