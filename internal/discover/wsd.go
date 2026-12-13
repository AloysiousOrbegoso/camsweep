package discover

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"net/netip"
	"strings"
	"time"

	"github.com/AloysiousOrbegoso/camsweep/internal/netinfo"
)

// ONVIFInfo is a WS-Discovery ProbeMatch: the device announced itself as an
// ONVIF device. CamSweep records it but never contacts the addresses in XAddrs.
type ONVIFInfo struct {
	Types            []string `json:"types,omitempty"`
	Scopes           []string `json:"scopes,omitempty"` // often name, hardware model and location
	XAddrs           []string `json:"service_addresses,omitempty"`
	VideoTransmitter bool     `json:"network_video_transmitter"`
}

const wsdProbe = `<?xml version="1.0" encoding="UTF-8"?>` +
	`<e:Envelope xmlns:e="http://www.w3.org/2003/05/soap-envelope"` +
	` xmlns:w="http://schemas.xmlsoap.org/ws/2004/08/addressing"` +
	` xmlns:d="http://schemas.xmlsoap.org/ws/2005/04/discovery"` +
	` xmlns:dn="http://www.onvif.org/ver10/network/wsdl">` +
	`<e:Header>` +
	`<w:MessageID>uuid:%s</w:MessageID>` +
	`<w:To e:mustUnderstand="true">urn:schemas-xmlsoap-org:ws:2005:04:discovery</w:To>` +
	`<w:Action e:mustUnderstand="true">http://schemas.xmlsoap.org/ws/2005/04/discovery/Probe</w:Action>` +
	`</e:Header>` +
	`<e:Body><d:Probe><d:Types>dn:NetworkVideoTransmitter</d:Types></d:Probe></e:Body>` +
	`</e:Envelope>`

var wsdGroup = netip.MustParseAddrPort("239.255.255.250:3702")

func queryWSD(ctx context.Context, info *netinfo.Info, plan netinfo.Plan, window time.Duration) (map[netip.Addr]*ONVIFInfo, error) {
	return QueryONVIF(ctx, info, plan, wsdGroup, window)
}

// QueryONVIF sends a WS-Discovery probe to target and collects the answers from
// devices inside plan for window. Run uses the standard multicast group; a
// single address inside plan can be given instead, which lets tests use a
// responder on loopback. Any other target is refused, so nothing leaves the
// local network.
func QueryONVIF(ctx context.Context, info *netinfo.Info, plan netinfo.Plan, target netip.AddrPort, window time.Duration) (map[netip.Addr]*ONVIFInfo, error) {
	if target != wsdGroup && !plan.Contains(target.Addr()) {
		return nil, fmt.Errorf("refusing to probe %s: outside the scanned network", target)
	}
	probe := fmt.Sprintf(wsdProbe, newUUID())
	pkts, err := askMulticast(ctx, info, target, 1, []byte(probe), window)
	if err != nil {
		return nil, err
	}
	out := map[netip.Addr]*ONVIFInfo{}
	for _, p := range pkts {
		if !plan.Contains(p.from) {
			continue
		}
		if m, ok := parseProbeMatch(p.data); ok {
			if cur := out[p.from]; cur != nil {
				m.VideoTransmitter = m.VideoTransmitter || cur.VideoTransmitter
			}
			out[p.from] = &m
		}
	}
	return out, nil
}

// parseProbeMatch reads a WS-Discovery ProbeMatches message. Element names are
// matched without namespaces, as devices use many different prefixes.
func parseProbeMatch(data []byte) (ONVIFInfo, bool) {
	var env struct {
		Matches []struct {
			Types  string `xml:"Types"`
			Scopes string `xml:"Scopes"`
			XAddrs string `xml:"XAddrs"`
		} `xml:"Body>ProbeMatches>ProbeMatch"`
	}
	if err := newXMLDecoder(bytes.NewReader(data)).Decode(&env); err != nil || len(env.Matches) == 0 {
		return ONVIFInfo{}, false
	}
	var info ONVIFInfo
	for _, m := range env.Matches {
		for _, t := range strings.Fields(m.Types) {
			t = cleanText(t)
			if len(info.Types) < 20 {
				info.Types = appendUnique(info.Types, t)
			}
			if strings.HasSuffix(t, "NetworkVideoTransmitter") {
				info.VideoTransmitter = true
			}
		}
		for _, s := range strings.Fields(m.Scopes) {
			if len(info.Scopes) < 20 {
				info.Scopes = appendUnique(info.Scopes, cleanText(s))
			}
		}
		for _, x := range strings.Fields(m.XAddrs) {
			if len(info.XAddrs) < 5 {
				info.XAddrs = appendUnique(info.XAddrs, cleanText(x))
			}
		}
	}
	return info, true
}

// newUUID returns a random (version 4) UUID for the probe's MessageID.
func newUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
