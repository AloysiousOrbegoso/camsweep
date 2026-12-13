package discover

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/AloysiousOrbegoso/camsweep/internal/netinfo"
	"github.com/AloysiousOrbegoso/camsweep/internal/probe"
)

// SSDPInfo is what a device announced over SSDP/UPnP.
type SSDPInfo struct {
	Server  string       `json:"server,omitempty"`
	Types   []string     `json:"types,omitempty"` // ST values, e.g. "urn:schemas-upnp-org:device:MediaRenderer:1"
	Devices []UPnPDevice `json:"devices,omitempty"`

	locations []string
}

// UPnPDevice is the top-level device from a UPnP description document.
type UPnPDevice struct {
	DeviceType   string `json:"device_type,omitempty" xml:"deviceType"`
	FriendlyName string `json:"friendly_name,omitempty" xml:"friendlyName"`
	Manufacturer string `json:"manufacturer,omitempty" xml:"manufacturer"`
	ModelName    string `json:"model_name,omitempty" xml:"modelName"`
	ModelNumber  string `json:"model_number,omitempty" xml:"modelNumber"`
	Description  string `json:"model_description,omitempty" xml:"modelDescription"`
}

const ssdpSearch = "M-SEARCH * HTTP/1.1\r\n" +
	"HOST: 239.255.255.250:1900\r\n" +
	"MAN: \"ssdp:discover\"\r\n" +
	"MX: 2\r\n" +
	"ST: ssdp:all\r\n" +
	"USER-AGENT: camsweep UPnP/1.1\r\n\r\n"

const (
	maxDescription = 256 << 10
	// descriptionBudget bounds all description fetches together, so slow devices
	// cannot use up the time meant for probing.
	descriptionBudget  = 10 * time.Second
	descriptionWorkers = 16
)

func querySSDP(ctx context.Context, info *netinfo.Info, plan netinfo.Plan, window time.Duration) (map[netip.Addr]*SSDPInfo, error) {
	pkts, err := askMulticast(ctx, info, netip.MustParseAddrPort("239.255.255.250:1900"), 1, []byte(ssdpSearch), window)
	if err != nil {
		return nil, err
	}
	out := map[netip.Addr]*SSDPInfo{}
	for _, p := range pkts {
		if plan.Contains(p.from) {
			parseSSDP(p.from, p.data, out)
		}
	}

	fetchDescriptions(ctx, out, descriptionBudget)
	return out, nil
}

// fetchDescriptions adds each device's UPnP description to out, several devices
// at a time, and gives up when budget has passed.
func fetchDescriptions(ctx context.Context, out map[netip.Addr]*SSDPInfo, budget time.Duration) {
	ctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	client := probe.NewLocalHTTPClient(3 * time.Second)
	sem := make(chan struct{}, descriptionWorkers)
	var wg sync.WaitGroup
	for addr, s := range out {
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer func() { <-sem; wg.Done() }()
			for _, loc := range s.locations {
				if ctx.Err() != nil {
					return
				}
				if !safeLocation(loc, addr) {
					continue
				}
				if d, err := fetchDescription(ctx, client, loc); err == nil {
					s.Devices = append(s.Devices, d)
				}
			}
		}()
	}
	wg.Wait()
}

// parseSSDP records one M-SEARCH reply (an HTTP response over UDP).
func parseSSDP(from netip.Addr, data []byte, out map[netip.Addr]*SSDPInfo) {
	resp, err := http.ReadResponse(bufio.NewReader(bytes.NewReader(data)), nil)
	if err != nil {
		return
	}
	resp.Body.Close()
	s := out[from]
	if s == nil {
		s = &SSDPInfo{}
		out[from] = s
	}
	if v := cleanText(resp.Header.Get("Server")); v != "" && s.Server == "" {
		s.Server = v
	}
	if v := cleanText(resp.Header.Get("St")); v != "" && len(s.Types) < 20 {
		s.Types = appendUnique(s.Types, v)
	}
	if v := strings.TrimSpace(resp.Header.Get("Location")); v != "" && len(s.locations) < 5 {
		s.locations = appendUnique(s.locations, v)
	}
}

// safeLocation allows fetching a description URL only if it is plain HTTP to the
// IP address that sent the reply. Hostnames are refused: resolving them could
// send a DNS query off the machine, and a reply must not point us elsewhere.
func safeLocation(loc string, from netip.Addr) bool {
	u, err := url.Parse(loc)
	if err != nil || u.Scheme != "http" || u.User != nil {
		return false
	}
	addr, err := netip.ParseAddr(u.Hostname())
	return err == nil && addr.Unmap() == from
}

func fetchDescription(ctx context.Context, client *http.Client, loc string) (UPnPDevice, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, loc, nil)
	if err != nil {
		return UPnPDevice{}, err
	}
	req.Header.Set("User-Agent", "camsweep")
	resp, err := client.Do(req)
	if err != nil {
		return UPnPDevice{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return UPnPDevice{}, io.ErrUnexpectedEOF
	}
	return parseDescription(io.LimitReader(resp.Body, maxDescription))
}

// parseDescription reads the root device of a UPnP device description.
func parseDescription(r io.Reader) (UPnPDevice, error) {
	// A device may keep the connection open after the document, so a read error
	// matters only if what did arrive cannot be parsed.
	data, readErr := io.ReadAll(r)
	doc, err := decodeXML[struct {
		Device UPnPDevice `xml:"device"`
	}](data)
	if err != nil {
		return UPnPDevice{}, errors.Join(err, readErr)
	}
	d := doc.Device
	d.DeviceType = cleanText(d.DeviceType)
	d.FriendlyName = cleanText(d.FriendlyName)
	d.Manufacturer = cleanText(d.Manufacturer)
	d.ModelName = cleanText(d.ModelName)
	d.ModelNumber = cleanText(d.ModelNumber)
	d.Description = cleanText(d.Description)
	return d, nil
}
