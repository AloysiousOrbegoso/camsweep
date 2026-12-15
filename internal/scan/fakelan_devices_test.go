package scan

import (
	"context"
	"encoding/xml"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/AloysiousOrbegoso/camsweep/internal/discover"
	"github.com/AloysiousOrbegoso/camsweep/internal/oui"
	"github.com/AloysiousOrbegoso/camsweep/internal/probe"
	"github.com/AloysiousOrbegoso/camsweep/internal/score"
	"github.com/AloysiousOrbegoso/camsweep/scripts/fakelan/devices"
)

// MACs used by the namespace rig (scripts/fakelan/setup.sh), reused here.
var (
	macCamera  = net.HardwareAddr{0x00, 0xbc, 0x99, 0x11, 0x22, 0x33} // Hikvision
	macPrinter = net.HardwareAddr{0x00, 0x01, 0xe6, 0x44, 0x55, 0x66} // Hewlett Packard
	macPhone   = net.HardwareAddr{0xda, 0xa1, 0x19, 0x77, 0x88, 0x99} // locally administered
)

// loopbackDevice starts imitation srv on loopback and returns it as a device
// that has been probed by the real identify step. Multicast is not covered
// here (the rig does that); SSDP is replaced by fetching the description
// document, which is what the SSDP stage does with a LOCATION.
func loopbackDevice(t *testing.T, ctx context.Context, db *oui.DB, start func(devices.Config) (*devices.Server, error), mac net.HardwareAddr, gateway, ssdp bool) Device {
	t.Helper()
	srv, err := start(devices.Config{IP: "127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(srv.Close)
	ports := []probe.PortSpec{{Port: srv.HTTPPort, Proto: probe.ProtoHTTP, Label: "web page"}}
	if srv.RTSPPort != 0 {
		ports = append(ports, probe.PortSpec{Port: srv.RTSPPort, Proto: probe.ProtoRTSP, Label: "RTSP video stream"})
	}
	h := discover.Host{IP: netip.MustParseAddr("127.0.0.1"), MAC: mac, IsGateway: gateway}
	if ssdp {
		resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/desc.xml", srv.HTTPPort))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var doc struct {
			Device discover.UPnPDevice `xml:"device"`
		}
		if err := xml.NewDecoder(resp.Body).Decode(&doc); err != nil {
			t.Fatal(err)
		}
		h.SSDP = &discover.SSDPInfo{Devices: []discover.UPnPDevice{doc.Device}}
	}
	devs := []Device{{Host: h, Vendor: db.Lookup(mac)}}
	if stopped, _ := fixtureIdentify(ctx, devs, []int{0}, ports); stopped {
		t.Fatal("identification stopped early")
	}
	return devs[0]
}

// TestFakeLANLoopbackBands checks the verdict for each kind of device. The
// camera also gets its ONVIF and RTSP checks in TestFakeLANCameraScoredLikely.
func TestFakeLANLoopbackBands(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := oui.Load()
	if err != nil {
		t.Fatal(err)
	}

	cam := loopbackDevice(t, ctx, db, devices.Camera, macCamera, false, true)
	prn := loopbackDevice(t, ctx, db, devices.Printer, macPrinter, false, true)
	rtr := loopbackDevice(t, ctx, db, devices.Router, nil, true, false)
	// A phone has no services; it only has a randomized address.
	phn := Device{Host: discover.Host{IP: netip.MustParseAddr("127.0.0.2"), MAC: macPhone}, Vendor: db.Lookup(macPhone)}
	all := []Device{cam, prn, rtr, phn}
	rate(all)
	cam, prn, rtr, phn = all[0], all[1], all[2], all[3]

	if !phn.Vendor.Randomized {
		t.Error("the phone's address was not recognised as randomized")
	}
	if cam.Vendor.Category != oui.Strong {
		t.Errorf("camera vendor = %+v, want a strong camera vendor", cam.Vendor)
	}
	if cam.Score.Band != score.BandLikely {
		t.Errorf("camera = %+v, want %q", cam.Score, score.BandLikely)
	}
	for name, d := range map[string]Device{"printer": prn, "router": rtr, "phone": phn} {
		if d.Score.Band != score.BandUnlikely {
			t.Errorf("%s = %+v, want %q", name, d.Score, score.BandUnlikely)
		}
	}
	if !rtr.IsGateway || !hasReason(rtr.Score, "router") {
		t.Errorf("router not labelled as router: %+v", rtr.Score)
	}
	if !hasReason(prn.Score, "printer") {
		t.Errorf("printer reasons do not say printer: %+v", prn.Score)
	}
}

func hasReason(v *score.Verdict, word string) bool {
	for _, r := range v.Reasons {
		if strings.Contains(r.Text, word) {
			return true
		}
	}
	return false
}
