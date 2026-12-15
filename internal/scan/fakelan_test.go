package scan

import (
	"bufio"
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/AloysiousOrbegoso/camsweep/internal/discover"
	"github.com/AloysiousOrbegoso/camsweep/internal/netinfo"
	"github.com/AloysiousOrbegoso/camsweep/internal/probe"
	"github.com/AloysiousOrbegoso/camsweep/internal/score"
)

// fakeONVIF answers WS-Discovery probes on loopback as a camera would.
func fakeONVIF(t *testing.T) netip.AddrPort {
	t.Helper()
	const match = `<?xml version="1.0" encoding="UTF-8"?>` +
		`<s:Envelope xmlns:s="http://www.w3.org/2003/05/soap-envelope"` +
		` xmlns:d="http://schemas.xmlsoap.org/ws/2005/04/discovery">` +
		`<s:Body><d:ProbeMatches><d:ProbeMatch>` +
		`<d:Types>dn:NetworkVideoTransmitter</d:Types>` +
		`<d:Scopes>onvif://www.onvif.org/name/FakeCam</d:Scopes>` +
		`</d:ProbeMatch></d:ProbeMatches></s:Body></s:Envelope>`
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	go func() {
		buf := make([]byte, 8<<10)
		for {
			n, from, err := conn.ReadFromUDPAddrPort(buf)
			if err != nil {
				return // closed
			}
			if strings.Contains(string(buf[:n]), "NetworkVideoTransmitter") {
				_, _ = conn.WriteToUDPAddrPort([]byte(match), from)
			}
		}
	}()
	return conn.LocalAddr().(*net.UDPAddr).AddrPort()
}

// fakeRTSP answers OPTIONS and nothing else: there is no stream to open.
func fakeRTSP(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return // closed
			}
			go func() {
				defer conn.Close()
				_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
				r := bufio.NewReader(conn)
				for first := true; ; first = false {
					line, err := r.ReadString('\n')
					if err != nil || (first && !strings.HasPrefix(line, "OPTIONS ")) {
						return
					}
					if strings.TrimSpace(line) == "" {
						break
					}
				}
				_, _ = conn.Write([]byte("RTSP/1.0 200 OK\r\nCSeq: 1\r\nPublic: OPTIONS, DESCRIBE\r\n\r\n"))
			}()
		}
	}()
	return l.Addr().(*net.TCPAddr).Port
}

// TestFakeLANCameraScoredLikely runs discovery, identification and scoring
// against an imitation camera. It uses loopback, so real multicast is not
// covered here.
func TestFakeLANCameraScoredLikely(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<title>IP Camera</title>"))
	}))
	defer web.Close()
	ports := []probe.PortSpec{
		{Port: web.Listener.Addr().(*net.TCPAddr).Port, Proto: probe.ProtoHTTP, Label: "web page"},
		{Port: fakeRTSP(t), Proto: probe.ProtoRTSP, Label: "RTSP video stream"},
	}

	addr := netip.MustParseAddr("127.0.0.1")
	info := &netinfo.Info{Addr: addr}
	plan := netinfo.Plan{Ranges: []netip.Prefix{netip.PrefixFrom(addr, 32)}}
	onvif, err := discover.QueryONVIF(ctx, info, plan, fakeONVIF(t), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if onvif[addr] == nil {
		t.Fatal("the imitation camera did not answer the WS-Discovery probe")
	}

	devices := []Device{{Host: discover.Host{IP: addr, ONVIF: onvif[addr]}}}
	if stopped, _ := fixtureIdentify(ctx, devices, []int{0}, ports); stopped {
		t.Fatal("identification stopped early")
	}
	rate(devices)

	v := devices[0].Score
	if v == nil || v.Band != score.BandLikely {
		t.Fatalf("verdict = %+v, want %q", v, score.BandLikely)
	}
	// ONVIF alone would reach the band, so check the other evidence counted too.
	var points []int
	for _, r := range v.Reasons {
		points = append(points, r.Points)
	}
	if want := []int{70, 45, 35}; !slices.Equal(points, want) {
		t.Errorf("reason points %v, want %v: %+v", points, want, v.Reasons)
	}
}

func TestQueryONVIFStaysLocal(t *testing.T) {
	info := &netinfo.Info{Addr: netip.MustParseAddr("127.0.0.1")}
	plan := netinfo.Plan{Ranges: []netip.Prefix{netip.MustParsePrefix("127.0.0.1/32")}}
	_, err := discover.QueryONVIF(context.Background(), info, plan,
		netip.MustParseAddrPort("203.0.113.9:3702"), time.Millisecond)
	if err == nil {
		t.Error("probed an address outside the scanned network")
	}
}
