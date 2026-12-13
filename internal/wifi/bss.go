package wifi

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net"
)

// Layout of the Windows WLAN_BSS_LIST and WLAN_BSS_ENTRY structures. It is
// decoded from bytes so it can be tested on any OS.
const (
	bssListHeader = 8 // dwTotalSize, dwNumberOfItems
	bssEntrySize  = 360

	offSSIDLen   = 0
	offSSID      = 4
	offBSSID     = 40
	offRSSI      = 56
	offCaps      = 88
	offFrequency = 92 // kHz
	offIEOffset  = 352
	offIESize    = 356

	capPrivacy = 0x0010
)

func decodeBSSList(b []byte) ([]Network, error) {
	le := binary.LittleEndian
	if len(b) < bssListHeader {
		return nil, fmt.Errorf("network list is too short (%d bytes)", len(b))
	}
	count := int(le.Uint32(b[4:]))
	if count < 0 || count > (len(b)-bssListHeader)/bssEntrySize {
		return nil, fmt.Errorf("network list claims %d entries in %d bytes", count, len(b))
	}
	var out []Network
	for i := range count {
		start := bssListHeader + i*bssEntrySize
		e := b[start : start+bssEntrySize]
		ssid := e[offSSID : offSSID+min(int(le.Uint32(e[offSSIDLen:])), 32)]
		ssid = bytes.TrimRight(ssid, "\x00") // some hidden networks send zeros
		mhz := int(le.Uint32(e[offFrequency:])) / 1000
		var ies []byte
		// The information elements are placed relative to their own entry.
		from := start + int(le.Uint32(e[offIEOffset:]))
		if to := from + int(le.Uint32(e[offIESize:])); from >= start && to >= from && to <= len(b) {
			ies = b[from:to]
		}
		out = append(out, Network{
			SSID:      string(ssid),
			Hidden:    len(ssid) == 0,
			BSSID:     net.HardwareAddr(e[offBSSID : offBSSID+6]).String(),
			SignalDBm: int(int32(le.Uint32(e[offRSSI:]))),
			Channel:   channelFromMHz(mhz),
			Band:      bandFromMHz(mhz),
			Security:  securityFromBeacon(le.Uint16(e[offCaps:])&capPrivacy != 0, ies),
		})
	}
	return out, nil
}

// securityFromBeacon reads the RSN and WPA information elements of a beacon.
func securityFromBeacon(privacy bool, ies []byte) string {
	wpa := false
	for len(ies) >= 2 {
		id, n := ies[0], int(ies[1])
		if len(ies) < 2+n {
			break
		}
		body := ies[2 : 2+n]
		ies = ies[2+n:]
		switch {
		case id == 48:
			return rsnSecurity(body)
		case id == 221 && bytes.HasPrefix(body, []byte{0x00, 0x50, 0xf2, 0x01}):
			wpa = true
		}
	}
	switch {
	case wpa:
		return "WPA"
	case privacy:
		return "WEP"
	}
	return Open
}

// rsnSecurity names the key management in an RSN element: version (2), group
// cipher (4), pairwise ciphers (2 + 4n), then key management suites (2 + 4n).
func rsnSecurity(b []byte) string {
	const fallback = "WPA2"
	if len(b) < 8 {
		return fallback
	}
	i := 8 + 4*int(binary.LittleEndian.Uint16(b[6:]))
	if len(b) < i+2 {
		return fallback
	}
	count := int(binary.LittleEndian.Uint16(b[i:]))
	var psk, sae, eap, owe bool
	for i += 2; count > 0 && len(b) >= i+4; i, count = i+4, count-1 {
		if !bytes.Equal(b[i:i+3], []byte{0x00, 0x0f, 0xac}) {
			continue
		}
		switch b[i+3] {
		case 1, 3, 5, 11, 12, 13:
			eap = true
		case 2, 4, 6:
			psk = true
		case 8, 9, 24, 25:
			sae = true
		case 18:
			owe = true
		}
	}
	switch {
	case sae && psk:
		return "WPA2/WPA3-Personal"
	case sae:
		return "WPA3-Personal"
	case psk:
		return "WPA2-Personal"
	case eap:
		return "WPA2/WPA3-Enterprise"
	case owe:
		return "Enhanced Open"
	}
	return fallback
}

// allRadiosOff reads a WLAN_RADIO_STATE: a count, then an index, software state
// and hardware state for each radio.
func allRadiosOff(b []byte) bool {
	const off = 2
	le := binary.LittleEndian
	if len(b) < 4 {
		return false
	}
	n := int(le.Uint32(b))
	if n <= 0 || n > (len(b)-4)/12 {
		return false
	}
	for i := range n {
		e := b[4+i*12:]
		if le.Uint32(e[4:]) != off && le.Uint32(e[8:]) != off {
			return false
		}
	}
	return true
}

// connectionBSSID reads the access point address from a
// WLAN_CONNECTION_ATTRIBUTES, or returns "" when not connected.
func connectionBSSID(b []byte) string {
	const connected, offState, offAddr = 1, 0, 560
	if len(b) < offAddr+6 || binary.LittleEndian.Uint32(b[offState:]) != connected {
		return ""
	}
	return net.HardwareAddr(b[offAddr : offAddr+6]).String()
}

// connectionSSID reads the network name from a WLAN_CONNECTION_ATTRIBUTES, or
// returns "" when not connected.
func connectionSSID(b []byte) string {
	const connected, offState, offLen, offName = 1, 0, 520, 524
	if len(b) < offName+32 || binary.LittleEndian.Uint32(b[offState:]) != connected {
		return ""
	}
	n := binary.LittleEndian.Uint32(b[offLen:])
	if n > 32 {
		return ""
	}
	return string(b[offName : offName+int(n)])
}
