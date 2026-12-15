//go:build linux && fakelan

package scan

import (
	"context"
	"net/netip"
	"testing"
	"time"

	"github.com/AloysiousOrbegoso/camsweep/internal/oui"
	"github.com/AloysiousOrbegoso/camsweep/internal/score"
)

// TestFakeLANRig runs the real scan against the namespace rig built by
// scripts/fakelan/setup.sh. Run it inside the scanner namespace:
//
//	sudo ip netns exec fl-scan /tmp/scan.test -test.run TestFakeLANRig -test.v
func TestFakeLANRig(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	res, err := Run(ctx, Options{Iface: "sc0", CIDR: "10.77.0.0/24"})
	if err != nil {
		t.Fatalf("scan failed; is the rig up and are you in fl-scan? %v", err)
	}
	byIP := map[netip.Addr]Device{}
	for _, d := range res.Devices {
		byIP[d.IP] = d
		t.Logf("%s %s %q score=%v", d.IP, d.MAC, d.Vendor.Org, d.Score)
	}
	get := func(ip string) Device {
		d, ok := byIP[netip.MustParseAddr(ip)]
		if !ok {
			t.Fatalf("%s was not discovered", ip)
		}
		return d
	}

	cam := get("10.77.0.20")
	if cam.Score == nil || cam.Score.Band != score.BandLikely {
		t.Errorf("camera = %+v, want %q", cam.Score, score.BandLikely)
	}
	if cam.ONVIF == nil || !cam.ONVIF.VideoTransmitter {
		t.Error("multicast WS-Discovery did not find the camera")
	}
	if cam.Vendor.Category != oui.Strong {
		t.Errorf("camera vendor = %+v", cam.Vendor)
	}
	prn := get("10.77.0.30")
	if prn.Score == nil || prn.Score.Band != score.BandUnlikely {
		t.Errorf("printer = %+v, want %q", prn.Score, score.BandUnlikely)
	}
	if prn.SSDP == nil || len(prn.SSDP.Devices) == 0 {
		t.Error("multicast SSDP did not find the printer's description")
	}
	phn := get("10.77.0.40")
	if !phn.Vendor.Randomized {
		t.Error("phone address not seen as randomized")
	}
	if phn.Score == nil || phn.Score.Band != score.BandUnlikely {
		t.Errorf("phone = %+v, want %q", phn.Score, score.BandUnlikely)
	}
	rtr := get("10.77.0.1")
	if !rtr.IsGateway || !hasReason(rtr.Score, "router") {
		t.Errorf("router not labelled as router: gateway=%v %+v", rtr.IsGateway, rtr.Score)
	}
}
