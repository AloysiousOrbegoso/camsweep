package wifi

import (
	"encoding/binary"
	"errors"
	"os"
	"reflect"
	"slices"
	"testing"
)

// The fixtures are synthetic: they copy each tool's layout with invented names
// and locally administered addresses.
func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("../../testdata/wifi/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func check(t *testing.T, got, want []Network) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d networks, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if !reflect.DeepEqual(got[i], want[i]) {
			t.Errorf("network %d:\n got %+v\nwant %+v", i, got[i], want[i])
		}
	}
}

func estimated(n Network, percent int) Network {
	n.SignalDBm, n.SignalEstimated = percentToDBm(percent), true
	return n
}

func TestParseNetsh(t *testing.T) {
	check(t, parseNetsh(fixture(t, "netsh_networks_en.txt")), []Network{
		estimated(Network{SSID: "Example Home", BSSID: "02:00:00:00:00:01", Channel: 6, Band: Band24, Security: "WPA2-Personal"}, 86),
		estimated(Network{SSID: "Example Home", BSSID: "02:00:00:00:00:02", Channel: 44, Band: Band5, Security: "WPA2-Personal"}, 40),
		estimated(Network{Hidden: true, BSSID: "02:00:00:00:00:03", Channel: 1, Security: Open}, 100),
		estimated(Network{SSID: "Cafe: Guest", BSSID: "02:00:00:00:00:04", Channel: 11, Security: "WEP"}, 0),
		estimated(Network{SSID: "Unknown Kind", BSSID: "02:00:00:00:00:05", Channel: 3}, 50),
	})
}

func TestParseNetshTranslated(t *testing.T) {
	check(t, parseNetsh(fixture(t, "netsh_networks_de.txt")), []Network{
		estimated(Network{SSID: "Beispiel", BSSID: "02:00:00:00:00:01", Channel: 6, Band: Band24, Security: "WPA2-Personal"}, 70),
	})
}

func TestParseNetshInterfaces(t *testing.T) {
	got := parseNetshInterfaces(fixture(t, "netsh_interfaces.txt"))
	if want := []string{"02:00:00:00:00:01"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestParseNmcli(t *testing.T) {
	check(t, parseNmcli(fixture(t, "nmcli.txt")), []Network{
		estimated(Network{SSID: "Example Home", BSSID: "02:00:00:00:00:01", Channel: 6, Band: Band24, Security: "WPA2", Connected: true}, 86),
		estimated(Network{Hidden: true, BSSID: "02:00:00:00:00:02", Channel: 44, Band: Band5, Security: Open}, 100),
		estimated(Network{SSID: `Cafe: Guest \ Bar`, BSSID: "02:00:00:00:00:03", Channel: 11, Band: Band24, Security: Open}, 40),
		estimated(Network{SSID: "Six", BSSID: "02:00:00:00:00:04", Channel: 5, Band: Band6, Security: "WPA3"}, 55),
	})
}

func TestParseIw(t *testing.T) {
	if got := parseIwInterfaces(fixture(t, "iw_dev.txt")); !slices.Equal(got, []string{"wlan0"}) {
		t.Errorf("interfaces: %v", got)
	}
	check(t, parseIwScan(fixture(t, "iw_scan.txt")), []Network{
		{SSID: "Example Home", BSSID: "02:00:00:00:00:01", SignalDBm: -47, Channel: 6, Band: Band24, Security: "WPA2", Connected: true},
		{Hidden: true, BSSID: "02:00:00:00:00:02", SignalDBm: -61, Channel: 44, Band: Band5, Security: "WPA3-Personal"},
		{SSID: "Café", BSSID: "02:00:00:00:00:03", SignalDBm: -80, Channel: 11, Band: Band24, Security: Open},
		{SSID: "Old", BSSID: "02:00:00:00:00:04", SignalDBm: -70, Channel: 1, Band: Band24, Security: "WEP"},
	})
}

func TestParseCoreWLAN(t *testing.T) {
	raw, err := parseCoreWLAN([]byte(fixture(t, "corewlan.json")))
	if err != nil {
		t.Fatal(err)
	}
	if raw.NamesWithheld {
		t.Error("names were not withheld")
	}
	check(t, raw.Networks, []Network{
		{SSID: "Example Home", BSSID: "02:00:00:00:00:01", SignalDBm: -48, Channel: 6, Band: Band24, Security: "WPA2-Personal", Connected: true},
		{Hidden: true, BSSID: "02:00:00:00:00:02", SignalDBm: -70, Channel: 44, Band: Band5, Security: Open},
	})

	raw, err = parseCoreWLAN([]byte(`{"state":"on","networks":[{"rssi":-40}]}`))
	if err != nil || !raw.NamesWithheld {
		t.Errorf("withheld names: %+v, %v", raw, err)
	}
	for state, want := range map[string]error{"noadapter": ErrNoAdapter, "off": ErrRadioOff} {
		if _, err := parseCoreWLAN([]byte(`{"state":"` + state + `"}`)); !errors.Is(err, want) {
			t.Errorf("state %s: got %v, want %v", state, err, want)
		}
	}
	for _, bad := range []string{`{"error":"busy"}`, `not json`} {
		if _, err := parseCoreWLAN([]byte(bad)); err == nil {
			t.Errorf("%s: expected an error", bad)
		}
	}
}

// bssList builds a WLAN_BSS_LIST with one entry, its information elements
// placed after the entry.
func bssList(ssid string, privacy bool, ies []byte) []byte {
	le := binary.LittleEndian
	b := make([]byte, bssListHeader+bssEntrySize)
	le.PutUint32(b[4:], 1)
	e := b[bssListHeader:]
	le.PutUint32(e[offSSIDLen:], uint32(len(ssid)))
	copy(e[offSSID:], ssid)
	copy(e[offBSSID:], []byte{2, 0, 0, 0, 0, 1})
	rssi := int32(-52)
	le.PutUint32(e[offRSSI:], uint32(rssi))
	if privacy {
		le.PutUint16(e[offCaps:], capPrivacy)
	}
	le.PutUint32(e[offFrequency:], 2437000)
	le.PutUint32(e[offIEOffset:], bssEntrySize)
	le.PutUint32(e[offIESize:], uint32(len(ies)))
	return append(b, ies...)
}

// rsn builds an RSN information element offering the given key management types.
func rsn(akms ...byte) []byte {
	body := []byte{1, 0, 0x00, 0x0f, 0xac, 4, 1, 0, 0x00, 0x0f, 0xac, 4, byte(len(akms)), 0}
	for _, a := range akms {
		body = append(body, 0x00, 0x0f, 0xac, a)
	}
	return append([]byte{48, byte(len(body))}, body...)
}

func TestDecodeBSSList(t *testing.T) {
	got, err := decodeBSSList(bssList("Example", true, rsn(2)))
	if err != nil {
		t.Fatal(err)
	}
	check(t, got, []Network{{SSID: "Example", BSSID: "02:00:00:00:00:01", SignalDBm: -52, Channel: 6, Band: Band24, Security: "WPA2-Personal"}})

	got, err = decodeBSSList(bssList("\x00\x00", false, nil))
	if err != nil || len(got) != 1 || !got[0].Hidden || got[0].SSID != "" {
		t.Errorf("zero-filled name: %+v, %v", got, err)
	}

	tooMany := bssList("x", false, nil)
	binary.LittleEndian.PutUint32(tooMany[4:], 2)
	for _, bad := range [][]byte{nil, tooMany} {
		if _, err := decodeBSSList(bad); err == nil {
			t.Errorf("%d bytes: expected an error", len(bad))
		}
	}
}

func TestSecurityFromBeacon(t *testing.T) {
	wpa1 := []byte{221, 4, 0x00, 0x50, 0xf2, 0x01}
	for _, tc := range []struct {
		privacy bool
		ies     []byte
		want    string
	}{
		{false, nil, Open},
		{true, nil, "WEP"},
		{true, wpa1, "WPA"},
		{true, append(slices.Clone(wpa1), rsn(2)...), "WPA2-Personal"},
		{true, rsn(2, 8), "WPA2/WPA3-Personal"},
		{true, rsn(8), "WPA3-Personal"},
		{true, rsn(1), "WPA2/WPA3-Enterprise"},
		{false, rsn(18), "Enhanced Open"},
		{true, []byte{48, 2, 1, 0}, "WPA2"},
		{true, []byte{48, 200}, "WEP"}, // truncated element
	} {
		if got := securityFromBeacon(tc.privacy, tc.ies); got != tc.want {
			t.Errorf("privacy=%v ies=%x: got %q, want %q", tc.privacy, tc.ies, got, tc.want)
		}
	}
}

func TestAllRadiosOff(t *testing.T) {
	state := func(radios ...[2]uint32) []byte {
		b := binary.LittleEndian.AppendUint32(nil, uint32(len(radios)))
		for i, r := range radios {
			for _, v := range []uint32{uint32(i), r[0], r[1]} {
				b = binary.LittleEndian.AppendUint32(b, v)
			}
		}
		return b
	}
	on, softOff, hardOff := [2]uint32{1, 1}, [2]uint32{2, 1}, [2]uint32{1, 2}
	for _, tc := range []struct {
		b    []byte
		want bool
	}{
		{nil, false},
		{state(), false},
		{state(on), false},
		{state(softOff), true},
		{state(hardOff), true},
		{state(softOff, on), false},
	} {
		if got := allRadiosOff(tc.b); got != tc.want {
			t.Errorf("%x: got %v, want %v", tc.b, got, tc.want)
		}
	}
}

func TestConnectionBSSID(t *testing.T) {
	b := make([]byte, 600)
	copy(b[560:], []byte{2, 0, 0, 0, 0, 1})
	if got := connectionBSSID(b); got != "" {
		t.Errorf("not connected: got %q", got)
	}
	b[0] = 1
	if got := connectionBSSID(b); got != "02:00:00:00:00:01" {
		t.Errorf("got %q", got)
	}
}

// A name the system withheld must not be reported, or flagged, as hidden.
func TestWithheldNamesAreNotHidden(t *testing.T) {
	a, err := NewAnalyzer(nil)
	if err != nil {
		t.Fatal(err)
	}
	r := result(a, Raw{NamesWithheld: true, Networks: []Network{{Hidden: true, SignalDBm: -30}}})
	if r.Networks[0].Hidden || len(r.Networks[0].Flags) != 0 || len(r.Notices) != 1 {
		t.Errorf("got %+v", r)
	}
}
