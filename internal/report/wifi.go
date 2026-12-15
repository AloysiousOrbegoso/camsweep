package report

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/AloysiousOrbegoso/camsweep/internal/wifi"
)

// WriteWifiJSON writes a Wi-Fi result as indented JSON.
func WriteWifiJSON(w io.Writer, r wifi.Result) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(r); err != nil {
		return fmt.Errorf("writing JSON: %w", err)
	}
	return nil
}

// WriteWifiText writes a Wi-Fi result as plain text, flagged networks first.
func WriteWifiText(w io.Writer, r wifi.Result) error {
	var b strings.Builder
	b.WriteString("Nearby Wi-Fi networks\n")
	for _, n := range r.Notices {
		fmt.Fprintf(&b, "\n%s\n", wrap(n, 76))
	}
	for _, n := range r.Networks {
		writeNetwork(&b, n)
	}
	b.WriteString("\n")
	b.WriteString(wrap(wifiSummary(r.Networks), 76) + "\n")
	if _, err := io.WriteString(w, b.String()); err != nil {
		return fmt.Errorf("writing report: %w", err)
	}
	return nil
}

// wifiSummary says what the list of networks does and does not show.
func wifiSummary(networks []wifi.Network) string {
	flagged := 0
	for _, n := range networks {
		if len(n.Flags) > 0 {
			flagged++
		}
	}
	switch {
	case len(networks) == 0:
		return "This computer could not see any Wi-Fi networks. That does not mean there are none."
	case flagged == 0:
		return fmt.Sprintf("Networks seen: %d. Nothing was flagged among the networks this computer "+
			"could see. A camera can use a network that looks ordinary, or none at all.", len(networks))
	default:
		return fmt.Sprintf("Networks seen: %d. Flagged: %d. A flag is a hint about where to look, "+
			"not proof; the network may belong to a neighbor.", len(networks), flagged)
	}
}

func writeNetwork(b *strings.Builder, n wifi.Network) {
	fmt.Fprintf(b, "\n%s\n", networkName(n))
	if f := networkFacts(n); len(f) > 0 {
		fmt.Fprintf(b, "    %s\n", strings.Join(f, ", "))
	}
	for _, f := range n.Flags {
		fmt.Fprintf(b, "    ! %s\n", strings.ReplaceAll(wrap(f.Reason, 70), "\n", "\n      "))
	}
}

func networkName(n wifi.Network) string {
	name := networkLabel(n)
	if n.Connected {
		name += "  (the network you are on)"
	}
	return name
}

func networkLabel(n wifi.Network) string {
	name := quote(n.SSID)
	switch {
	case n.Hidden:
		name = "(hidden name)"
	case n.SSID == "":
		name = "(name not available)"
	}
	return name
}

func networkFacts(n wifi.Network) []string {
	var facts []string
	switch {
	case n.SignalDBm == 0:
	case n.SignalEstimated:
		facts = append(facts, fmt.Sprintf("signal about %d dBm", n.SignalDBm))
	default:
		facts = append(facts, fmt.Sprintf("signal %d dBm", n.SignalDBm))
	}
	if n.Channel != 0 {
		facts = append(facts, fmt.Sprintf("channel %d", n.Channel))
	}
	return append(facts, nonEmpty(n.Band, n.Security, n.BSSID, n.Vendor)...)
}
