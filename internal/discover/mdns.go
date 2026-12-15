package discover

import (
	"context"
	"net/netip"
	"slices"
	"strings"
	"time"
	"unicode"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/AloysiousOrbegoso/camsweep/internal/netinfo"
)

// MDNSInfo is what a device announced over multicast DNS (Bonjour).
type MDNSInfo struct {
	Hostnames []string `json:"hostnames,omitempty"` // e.g. "living-room-cam.local"
	Services  []string `json:"services,omitempty"`  // service types, e.g. "_rtsp._tcp"
	Instances []string `json:"instances,omitempty"` // instance names, e.g. "Front Door"
	TXT       []string `json:"txt,omitempty"`       // key=value hints, e.g. "md=Chromecast"
}

// mdnsServiceTypes are asked for by name, besides the generic enumeration.
func mdnsServiceTypes() []string {
	return []string{
		"_services._dns-sd._udp.local.",
		"_rtsp._tcp.local.",
		"_http._tcp.local.",
		"_hap._tcp.local.",
		"_onvif._tcp.local.",
		"_googlecast._tcp.local.",
		"_airplay._tcp.local.",
		"_ipp._tcp.local.",
		"_printer._tcp.local.",
		"_smb._tcp.local.",
	}
}

// mdnsQuery builds a PTR query for the service types. The "unicast response"
// bit asks responders to answer us directly.
func mdnsQuery() ([]byte, error) {
	b := dnsmessage.NewBuilder(nil, dnsmessage.Header{})
	b.EnableCompression()
	if err := b.StartQuestions(); err != nil {
		return nil, err
	}
	const unicastResponse = 0x8000
	for _, s := range mdnsServiceTypes() {
		name, err := dnsmessage.NewName(s)
		if err != nil {
			return nil, err
		}
		if err := b.Question(dnsmessage.Question{Name: name, Type: dnsmessage.TypePTR, Class: dnsmessage.ClassINET | unicastResponse}); err != nil {
			return nil, err
		}
	}
	return b.Finish()
}

func queryMDNS(ctx context.Context, info *netinfo.Info, window time.Duration) (map[netip.Addr]*MDNSInfo, error) {
	q, err := mdnsQuery()
	if err != nil {
		return nil, err
	}
	pkts, err := askMulticast(ctx, info, netip.MustParseAddrPort("224.0.0.251:5353"), 255, q, window)
	if err != nil {
		return nil, err
	}
	out := map[netip.Addr]*MDNSInfo{}
	for _, p := range pkts {
		parseMDNS(p.from, p.data, out)
	}
	return out, nil
}

// parseMDNS adds what one mDNS response says about its sender to out. Hostnames
// are taken from A records that point at the sender, or else from SRV targets.
func parseMDNS(from netip.Addr, data []byte, out map[netip.Addr]*MDNSInfo) {
	var p dnsmessage.Parser
	h, err := p.Start(data)
	if err != nil || !h.Response {
		return
	}
	if p.SkipAllQuestions() != nil {
		return
	}

	var (
		found    MDNSInfo
		hostAddr = map[string]netip.Addr{} // hostname -> IPv4 from A records
		srvHosts []string
	)
	// handle reads one record of any section; skip discards unwanted ones.
	handle := func(rh dnsmessage.ResourceHeader, skip func() error) error {
		name := trimLocal(rh.Name.String())
		switch rh.Type {
		case dnsmessage.TypeA:
			r, err := p.AResource()
			if err != nil {
				return err
			}
			hostAddr[name] = netip.AddrFrom4(r.A)
		case dnsmessage.TypePTR:
			r, err := p.PTRResource()
			if err != nil {
				return err
			}
			target := r.PTR.String()
			if strings.HasPrefix(name, "_services._dns-sd._udp") {
				found.Services = appendName(found.Services, cleanText(trimLocal(target)))
			} else {
				found.Services = appendName(found.Services, cleanText(name))
				found.Instances = appendName(found.Instances, instanceName(target))
			}
		case dnsmessage.TypeSRV:
			r, err := p.SRVResource()
			if err != nil {
				return err
			}
			srvHosts = append(srvHosts, trimLocal(r.Target.String()))
			found.Instances = appendName(found.Instances, instanceName(rh.Name.String()))
		case dnsmessage.TypeTXT:
			r, err := p.TXTResource()
			if err != nil {
				return err
			}
			for _, t := range r.TXT {
				if len(found.TXT) < maxTXT {
					found.TXT = appendUnique(found.TXT, cleanText(t))
				}
			}
		default:
			return skip()
		}
		return nil
	}

	for {
		rh, err := p.AnswerHeader()
		if err != nil {
			break
		}
		if handle(rh, p.SkipAnswer) != nil {
			return
		}
	}
	if p.SkipAllAuthorities() == nil {
		for {
			rh, err := p.AdditionalHeader()
			if err != nil {
				break
			}
			if handle(rh, p.SkipAdditional) != nil {
				break
			}
		}
	}

	addHost := func(host string) {
		if host = cleanText(host); host != "" {
			found.Hostnames = appendName(found.Hostnames, host+".local")
		}
	}
	for host, a := range hostAddr {
		if a == from {
			addHost(host)
		}
	}
	if len(found.Hostnames) == 0 {
		for _, host := range srvHosts {
			if a, ok := hostAddr[host]; !ok || a == from {
				addHost(host)
			}
		}
	}
	slices.Sort(found.Hostnames)
	if len(found.Hostnames)+len(found.Services)+len(found.Instances)+len(found.TXT) == 0 {
		return
	}

	cur := out[from]
	if cur == nil {
		cur = &MDNSInfo{}
		out[from] = cur
	}
	for _, s := range found.Hostnames {
		cur.Hostnames = appendName(cur.Hostnames, s)
	}
	for _, s := range found.Services {
		cur.Services = appendName(cur.Services, s)
	}
	for _, s := range found.Instances {
		cur.Instances = appendName(cur.Instances, s)
	}
	for _, s := range found.TXT {
		if len(cur.TXT) < maxTXT {
			cur.TXT = appendUnique(cur.TXT, s)
		}
	}
}

const (
	maxTXT   = 20
	maxNames = 32 // per list of hostnames, services or instances
)

// appendName is appendUnique for device-supplied lists, which must stay small.
func appendName(list []string, s string) []string {
	if len(list) >= maxNames {
		return list
	}
	return appendUnique(list, s)
}

func trimLocal(name string) string {
	return strings.TrimSuffix(strings.TrimSuffix(name, "."), ".local")
}

// instanceName turns "Front Door._rtsp._tcp.local." into "Front Door".
func instanceName(name string) string {
	name = trimLocal(name)
	if i := strings.Index(name, "._"); i > 0 {
		name = name[:i]
	}
	return cleanText(strings.ReplaceAll(name, `\032`, " "))
}

func appendUnique(list []string, s string) []string {
	if s == "" || slices.Contains(list, s) {
		return list
	}
	return append(list, s)
}

// cleanText makes device-supplied text safe to show.
func cleanText(s string) string {
	s = strings.ToValidUTF8(s, "")
	s = strings.Map(func(r rune) rune {
		// C0 and C1 controls drive terminals; bidi overrides reorder what is shown.
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return ' '
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 120 {
		s = string(r[:120]) + "…"
	}
	return s
}
