package discover

import (
	"context"
	"net"
	"net/netip"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

// DefaultPorts returns the TCP ports tried on every address. Connecting makes the OS
// resolve the address with ARP, which fills its neighbor table even when the port
// is closed; an open or refusing port also proves the host is there.
func DefaultPorts() []int { return []int{80, 443, 554, 8000, 8080} }

// discardPort receives one UDP datagram per address, for the same ARP side effect.
const discardPort = 9

type job struct {
	addr netip.Addr
	port int
}

// sweep contacts every address and returns those that answered on TCP (connected
// or refused). Answers are a bonus signal only; the neighbor table read afterwards
// is the main source of truth, because a host may drop every probe and still
// answer ARP.
//
// Jobs run port-major (every host on the first port, then every host on the next)
// so each host gets its ARP request early in the sweep.
func sweep(ctx context.Context, addrs []netip.Addr, opts Options) map[netip.Addr]bool {
	var (
		mu       sync.Mutex
		answered = make(map[netip.Addr]bool)
		done     atomic.Int64
	)
	ports := opts.Ports
	total := len(addrs) * len(ports)

	jobs := make(chan job)
	var wg sync.WaitGroup
	for range opts.Workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				mu.Lock()
				skip := answered[j.addr]
				mu.Unlock()
				if !skip {
					if j.port == ports[0] {
						sendUDP(j.addr)
					}
					if dialAnswers(ctx, j.addr, j.port, opts.DialTimeout) {
						mu.Lock()
						answered[j.addr] = true
						mu.Unlock()
					}
				}
				if opts.Progress != nil {
					opts.Progress(int(done.Add(1)), total)
				}
			}
		}()
	}

feed:
	for _, port := range ports {
		for _, a := range addrs {
			select {
			case jobs <- job{addr: a, port: port}:
			case <-ctx.Done():
				break feed
			}
		}
	}
	close(jobs)
	wg.Wait()
	return answered
}

func dialAnswers(ctx context.Context, addr netip.Addr, port int, timeout time.Duration) bool {
	d := net.Dialer{Timeout: timeout}
	conn, err := d.DialContext(ctx, "tcp4", net.JoinHostPort(addr.String(), strconv.Itoa(port)))
	if err == nil {
		conn.Close()
		return true
	}
	return isRefused(err)
}

func sendUDP(addr netip.Addr) {
	conn, err := net.DialUDP("udp4", nil, net.UDPAddrFromAddrPort(netip.AddrPortFrom(addr, discardPort)))
	if err != nil {
		return
	}
	_, _ = conn.Write([]byte{0})
	conn.Close()
}
