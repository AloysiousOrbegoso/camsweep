package wifi

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// parseCoreWLAN reads what the macOS bridge returns.
func parseCoreWLAN(b []byte) (Raw, error) {
	var doc struct {
		State, Error              string
		CurrentSSID, CurrentBSSID string
		Networks                  []struct {
			SSID, BSSID, Security string
			RSSI, Channel, Band   int
		}
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return Raw{}, fmt.Errorf("reading CoreWLAN result: %w", err)
	}
	switch {
	case doc.State == "noadapter":
		return Raw{}, ErrNoAdapter
	case doc.State == "off":
		return Raw{}, ErrRadioOff
	case doc.Error != "":
		return Raw{}, errors.New("CoreWLAN scan: " + doc.Error)
	}
	var raw Raw
	// Without location access every name and address comes back empty.
	named := false
	bands := map[int]string{1: Band24, 2: Band5, 3: Band6}
	for _, n := range doc.Networks {
		named = named || n.SSID != "" || n.BSSID != ""
		bssid := strings.ToLower(n.BSSID)
		connected := bssid != "" && bssid == strings.ToLower(doc.CurrentBSSID) ||
			bssid == "" && n.SSID != "" && n.SSID == doc.CurrentSSID
		raw.Networks = append(raw.Networks, Network{
			SSID: n.SSID, Hidden: n.SSID == "", BSSID: bssid,
			SignalDBm: n.RSSI, Channel: n.Channel, Band: bands[n.Band],
			Security: n.Security, Connected: connected,
		})
	}
	raw.NamesWithheld = len(raw.Networks) > 0 && !named
	return raw, nil
}
