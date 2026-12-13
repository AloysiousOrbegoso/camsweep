package report

import (
	"testing"
	"time"

	"github.com/AloysiousOrbegoso/camsweep/internal/wifi"
)

func TestViewDeviceFields(t *testing.T) {
	r := &Result{Devices: []Device{
		{IP: "192.168.1.2", MAC: "aa:bb:cc:dd:ee:ff", Vendor: "Hangzhou Hikvision Digital", VendorBrand: "Hikvision"},
		{IP: "192.168.1.3", Vendor: "Some Maker Ltd", RandomizedMAC: true},
	}}
	got := NewView(r, nil).Network.Devices
	if got[0].MAC != "aa:bb:cc:dd:ee:ff" || got[0].Vendor != "Hikvision" || got[0].Randomized {
		t.Errorf("brand device = %+v", got[0])
	}
	if got[1].Vendor != "Some Maker Ltd" || !got[1].Randomized {
		t.Errorf("unbranded device = %+v", got[1])
	}
}

func TestViewNetworkFields(t *testing.T) {
	n := wifi.Network{
		SSID: "Guest", BSSID: "aa:bb:cc:dd:ee:ff", SignalDBm: -41, SignalEstimated: true,
		Channel: 6, Band: "2.4 GHz", Security: "open", Connected: true, Vendor: "Maker",
	}
	got := NewView(nil, &wifi.Result{ScannedAt: time.Now(), Networks: []wifi.Network{n}}).Wifi.Networks[0]
	want := APView{
		Name: networkName(n), Label: networkLabel(n), BSSID: n.BSSID, Vendor: n.Vendor,
		SignalDBm: -41, SignalEstimated: true, Channel: 6, Band: n.Band, Security: n.Security, Connected: true,
	}
	want.Facts, want.Flags = got.Facts, got.Flags
	if got.Name == got.Label {
		t.Errorf("Label %q still carries the note about the network in use", got.Label)
	}
	if got.Label != want.Label || got.Name != want.Name || got.BSSID != want.BSSID || got.Vendor != want.Vendor ||
		got.SignalDBm != want.SignalDBm || !got.SignalEstimated || got.Channel != 6 ||
		got.Band != want.Band || got.Security != want.Security || !got.Connected {
		t.Errorf("network = %+v, want %+v", got, want)
	}
}
