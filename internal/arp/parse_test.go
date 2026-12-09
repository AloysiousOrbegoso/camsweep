package arp

import (
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"testing"
)

func load(t *testing.T, name string) io.Reader {
	t.Helper()
	b, err := os.ReadFile("../../testdata/arp/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.NewReader(string(b))
}

// summary renders entries after the same filtering Read applies.
func summary(entries []Entry) string {
	var s []string
	for _, e := range filterUsable(entries) {
		item := e.IP.String() + "=" + e.MAC.String()
		if e.IfName != "" {
			item += "@" + e.IfName
		}
		if e.IfIndex != 0 {
			item += "#" + strconv.Itoa(e.IfIndex)
		}
		s = append(s, item)
	}
	return strings.Join(s, " ")
}

func TestParsers(t *testing.T) {
	tests := []struct {
		name  string
		file  string
		parse func(io.Reader) ([]Entry, error)
		want  string
	}{
		{"linux /proc/net/arp", "linux_proc_net_arp.txt", ParseProcNetARP,
			"192.168.1.1=00:11:22:33:44:01@wlan0 192.168.1.23=0a:11:22:33:44:17@wlan0 " +
				"172.17.0.2=02:42:ac:11:00:02@docker0 192.168.1.50=00:11:22:33:44:32@wlan0"},
		{"linux ip neigh", "linux_ip_neigh.txt", ParseIPNeigh,
			"192.168.1.1=00:11:22:33:44:01@wlan0 192.168.1.23=0a:11:22:33:44:17@wlan0 " +
				"172.17.0.2=02:42:ac:11:00:02@docker0"},
		{"macOS arp -an (short octets, incomplete, broadcast, multicast)", "darwin_arp_an.txt", ParseBSDArp,
			"192.168.1.1=00:11:22:33:44:01@en0 192.168.1.23=0a:11:22:33:44:17@en0"},
		{"windows arp -a English", "windows_arp_a_en.txt", ParseWindowsArp,
			"192.168.1.1=00:11:22:33:44:01#11 192.168.1.23=0a:11:22:33:44:17#11 172.25.80.9=00:15:5d:00:00:09#44"},
		{"windows arp -a German", "windows_arp_a_de.txt", ParseWindowsArp,
			"192.168.1.1=00:11:22:33:44:01#11"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entries, err := tt.parse(load(t, tt.file))
			if err != nil {
				t.Fatal(err)
			}
			if got := summary(entries); got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestParseMAC(t *testing.T) {
	tests := map[string]string{
		"aa:bb:cc:dd:ee:ff": "aa:bb:cc:dd:ee:ff",
		"AA-BB-CC-DD-EE-FF": "aa:bb:cc:dd:ee:ff",
		"0:1b:2:dd:e:ff":    "00:1b:02:dd:0e:ff",
		"(incomplete)":      "",
		"aa:bb:cc:dd:ee":    "",
		"aa:bb:cc:dd:ee:fg": "",
		"aaa:bb:cc:dd:ee:f": "",
	}
	for in, want := range tests {
		mac, ok := parseMAC(in)
		got := ""
		if ok {
			got = mac.String()
		}
		if got != want {
			t.Errorf("parseMAC(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestUsableMAC(t *testing.T) {
	tests := []struct {
		mac  net.HardwareAddr
		want bool
	}{
		{net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}, true},
		{net.HardwareAddr{0x02, 0x11, 0x22, 0x33, 0x44, 0x55}, true}, // locally administered is still unicast
		{net.HardwareAddr{0, 0, 0, 0, 0, 0}, false},
		{net.HardwareAddr{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, false},
		{net.HardwareAddr{0x01, 0x00, 0x5e, 0x00, 0x00, 0xfb}, false},
		{net.HardwareAddr{0x00, 0x11}, false},
	}
	for _, tt := range tests {
		if got := UsableMAC(tt.mac); got != tt.want {
			t.Errorf("UsableMAC(%s) = %v, want %v", tt.mac, got, tt.want)
		}
	}
}
