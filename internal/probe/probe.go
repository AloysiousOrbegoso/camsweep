package probe

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strconv"
	"sync"
	"time"
)

// Result is everything the probes found on one device.
type Result struct {
	OpenPorts []int      `json:"open_ports"`
	HTTP      []HTTPInfo `json:"http,omitempty"`
	RTSP      []RTSPInfo `json:"rtsp,omitempty"`
}

// Prober checks devices politely: a few connections per device at a time and
// short timeouts.
type Prober struct {
	Ports       []PortSpec
	DialTimeout time.Duration // per TCP connect (default 1s)
	ReadTimeout time.Duration // per HTTP or RTSP exchange (default 3s)
	PerHost     int           // concurrent connections per device (default 4)
	client      *http.Client
	once        sync.Once
}

func (p *Prober) init() {
	p.once.Do(func() {
		if p.DialTimeout <= 0 {
			p.DialTimeout = time.Second
		}
		if p.ReadTimeout <= 0 {
			p.ReadTimeout = 3 * time.Second
		}
		if p.PerHost <= 0 {
			p.PerHost = 4
		}
		p.client = NewLocalHTTPClient(p.ReadTimeout)
	})
}

// Probe checks every port in p.Ports on addr, then talks to the open web and
// RTSP ports. Failures just mean "nothing learned" and are not returned.
func (p *Prober) Probe(ctx context.Context, addr netip.Addr) Result {
	p.init()
	host := addr.String()
	sem := make(chan struct{}, p.PerHost)
	var (
		mu  sync.Mutex
		res Result
		wg  sync.WaitGroup
	)
	for _, spec := range p.Ports {
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				return
			}
			defer func() { <-sem }()

			if !p.isOpen(ctx, host, spec.Port) {
				return
			}
			mu.Lock()
			res.OpenPorts = append(res.OpenPorts, spec.Port)
			mu.Unlock()

			switch spec.Proto {
			case ProtoHTTP, ProtoHTTPS:
				info, err := fetchHTTP(ctx, p.client, host, spec.Port, spec.Proto == ProtoHTTPS)
				if err == nil {
					mu.Lock()
					res.HTTP = append(res.HTTP, info)
					mu.Unlock()
				}
			case ProtoRTSP:
				info, err := optionsRTSP(ctx, host, spec.Port, p.ReadTimeout)
				if err == nil {
					mu.Lock()
					res.RTSP = append(res.RTSP, info)
					mu.Unlock()
				}
			}
		}()
	}
	wg.Wait()
	slices.Sort(res.OpenPorts)
	slices.SortFunc(res.HTTP, func(a, b HTTPInfo) int { return a.Port - b.Port })
	slices.SortFunc(res.RTSP, func(a, b RTSPInfo) int { return a.Port - b.Port })
	return res
}

// isOpen connects and closes; nothing is sent.
func (p *Prober) isOpen(ctx context.Context, host string, port int) bool {
	d := net.Dialer{Timeout: p.DialTimeout}
	conn, err := d.DialContext(ctx, "tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		return false
	}
	conn.Close()
	return true
}
