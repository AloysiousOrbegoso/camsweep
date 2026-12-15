// Package scan runs a whole network scan: find the network, discover devices,
// identify them. The CLI and the GUI both call Run.
package scan

import (
	"context"
	"errors"
	"net/netip"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/AloysiousOrbegoso/camsweep/internal/discover"
	"github.com/AloysiousOrbegoso/camsweep/internal/netinfo"
	"github.com/AloysiousOrbegoso/camsweep/internal/oui"
	"github.com/AloysiousOrbegoso/camsweep/internal/probe"
	"github.com/AloysiousOrbegoso/camsweep/internal/score"
)

// Stages reported through Options.Progress.
const (
	StageFinding     = "finding devices"
	StageIdentifying = "identifying devices"
)

// Progress is one progress update.
type Progress struct {
	Stage       string
	Done, Total int
}

// Options configure a scan. Zero values take the defaults.
type Options struct {
	Iface       string // interface name; default: the one with the default route
	CIDR        string // range to scan; default: chosen by netinfo.PlanScan
	HostWorkers int    // devices identified at the same time (default 16)
	Progress    func(Progress)
	// ReverseDNS asks the router for device names. It is off by default: the
	// router may pass the question on to a server outside the local network.
	ReverseDNS bool
}

// Device is one device and everything learned about it. Score is the only judgement;
// everything else is what was observed.
type Device struct {
	discover.Host
	Vendor    oui.Vendor
	NetBIOS   string
	DNSName   string // the router's name for the device (reverse DNS)
	OpenPorts []probe.PortSpec
	HTTP      []probe.HTTPInfo
	RTSP      []probe.RTSPInfo

	Score *score.Verdict // nil for this computer
}

// Result is a finished scan.
type Result struct {
	Info     *netinfo.Info
	Plan     netinfo.Plan
	Devices  []Device
	Warnings []string
	Started  time.Time
	Elapsed  time.Duration
}

// Run performs a scan. When ctx's deadline passes it returns partial results
// with a warning; when ctx is cancelled it returns ctx's error.
func Run(ctx context.Context, opts Options) (*Result, error) {
	started := time.Now()
	db, err := oui.Load()
	if err != nil {
		return nil, err
	}
	ports, err := probe.LoadPorts()
	if err != nil {
		return nil, err
	}
	info, err := netinfo.Detect(opts.Iface)
	if err != nil {
		return nil, err
	}
	plan, err := netinfo.PlanScan(info, opts.CIDR)
	if err != nil {
		return nil, err
	}
	report := func(p Progress) {
		if opts.Progress != nil {
			opts.Progress(p)
		}
	}

	dres, err := discover.Run(ctx, info, plan, discover.Options{
		Progress: func(done, total int) { report(Progress{StageFinding, done, total}) },
	})
	if err != nil {
		return nil, err
	}
	res := &Result{Info: info, Plan: plan, Started: started, Warnings: dres.Warnings}
	// discover.Run already warned if the deadline passed during discovery.
	expiredInDiscovery := ctx.Err() != nil

	devices := make([]Device, len(dres.Hosts))
	var toProbe []int
	for i, h := range dres.Hosts {
		devices[i] = Device{Host: h, Vendor: db.Lookup(h.MAC)}
		if !h.IsSelf {
			toProbe = append(toProbe, i)
		}
	}

	// Names come from the router only; nil means reverse DNS is skipped.
	var rdns *probe.ReverseDNS
	if opts.ReverseDNS {
		rdns = probe.NewReverseDNS(info.Gateway, info.Prefix, append([]netip.Addr{info.Addr}, info.LocalAddrs...))
	}
	stopped := identify(ctx, devices, toProbe, ports, rdns, opts.HostWorkers, report)
	if errors.Is(ctx.Err(), context.Canceled) {
		return nil, ctx.Err()
	}
	if stopped && !expiredInDiscovery {
		res.Warnings = append(res.Warnings,
			"The scan hit its time limit before every device was checked, so some details may be missing. Try a longer --timeout.")
	}
	rate(devices)
	res.Devices = devices
	res.Elapsed = time.Since(started)
	return res, nil
}

// identify probes the devices at idx in parallel. It reports whether it stopped
// early because ctx ended.
func identify(ctx context.Context, devices []Device, idx []int, ports []probe.PortSpec, rdns *probe.ReverseDNS, workers int, report func(Progress)) bool {
	if workers <= 0 {
		workers = 16
	}
	specs := map[int]probe.PortSpec{}
	for _, p := range ports {
		specs[p.Port] = p
	}
	prober := &probe.Prober{Ports: ports}
	jobs := make(chan int)
	var (
		wg   sync.WaitGroup
		done atomic.Int64
	)
	report(Progress{StageIdentifying, 0, len(idx)})
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				d := &devices[i]
				// Asked while the ports are probed, so a slow router adds no time.
				dnsName := make(chan string, 1)
				go func() {
					name, _ := rdns.Lookup(ctx, d.IP)
					dnsName <- name
				}()
				r := prober.Probe(ctx, d.IP)
				for _, p := range r.OpenPorts {
					d.OpenPorts = append(d.OpenPorts, specs[p])
				}
				d.HTTP, d.RTSP = r.HTTP, r.RTSP
				if name, err := probe.NetBIOSName(ctx, d.IP, time.Second); err == nil {
					d.NetBIOS = name
				}
				d.DNSName = <-dnsName
				report(Progress{StageIdentifying, int(done.Add(1)), len(idx)})
			}
		}()
	}
	stopped := false
feed:
	for _, i := range idx {
		select {
		case jobs <- i:
		case <-ctx.Done():
			stopped = true
			break feed
		}
	}
	close(jobs)
	wg.Wait()
	return stopped || ctx.Err() != nil
}

// Hostnames lists every name a device gave itself, without duplicates.
func (d Device) Hostnames() []string {
	var out []string
	add := func(s string) {
		if s != "" && !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	if d.MDNS != nil {
		for _, h := range d.MDNS.Hostnames {
			add(h)
		}
	}
	add(d.NetBIOS)
	add(d.DNSName)
	return out
}

// rate scores every device except this computer.
func rate(devices []Device) {
	for i := range devices {
		d := &devices[i]
		if d.IsSelf {
			continue
		}
		v := score.Evaluate(score.Input{
			IsGateway: d.IsGateway,
			Vendor:    d.Vendor,
			OpenPorts: d.OpenPorts,
			HTTP:      d.HTTP,
			RTSP:      d.RTSP,
			MDNS:      d.MDNS,
			SSDP:      d.SSDP,
			ONVIF:     d.ONVIF,
		})
		d.Score = &v
	}
}
