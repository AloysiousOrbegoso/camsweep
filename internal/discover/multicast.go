package discover

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"time"

	"golang.org/x/net/ipv4"

	"github.com/AloysiousOrbegoso/camsweep/internal/netinfo"
)

// Limits on what one query collects, so a flooding device cannot exhaust memory
// or crowd out the others.
const (
	maxRepliesPerSender = 128
	maxReplies          = 4096
	maxReplyBytes       = 8 << 20
)

// packet is one datagram received in reply to a multicast query.
type packet struct {
	from netip.Addr
	data []byte
}

// askMulticast sends payload to group from an ephemeral port on the scanned
// interface and collects unicast replies for window. Sending from an ephemeral
// port avoids fighting the OS for the well-known ports (5353, 1900, 3702) and
// makes responders reply directly to us.
func askMulticast(ctx context.Context, info *netinfo.Info, group netip.AddrPort, ttl int, payload []byte, window time.Duration) ([]packet, error) {
	conn, err := net.ListenUDP("udp4", net.UDPAddrFromAddrPort(netip.AddrPortFrom(info.Addr, 0)))
	if err != nil {
		return nil, fmt.Errorf("opening socket on %s: %w", info.Addr, err)
	}
	defer conn.Close()

	pc := ipv4.NewPacketConn(conn)
	// With two adapters on one network (e.g. Wi-Fi and Ethernet), make sure the
	// query leaves through the one being scanned.
	if ifc, err := net.InterfaceByIndex(info.Index); err == nil {
		_ = pc.SetMulticastInterface(ifc)
	}
	_ = pc.SetMulticastTTL(ttl)
	_ = pc.SetMulticastLoopback(false)

	dst := net.UDPAddrFromAddrPort(group)
	if _, err := conn.WriteToUDP(payload, dst); err != nil {
		return nil, fmt.Errorf("sending to %s: %w", group, err)
	}
	// Repeat once: multicast over Wi-Fi is lossy.
	time.AfterFunc(window/3, func() { _, _ = conn.WriteToUDP(payload, dst) })

	deadline := time.Now().Add(window)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	_ = conn.SetReadDeadline(deadline)
	stop := context.AfterFunc(ctx, func() { _ = conn.SetReadDeadline(time.Now()) })
	defer stop()

	var (
		out   []packet
		size  int
		count = map[netip.Addr]int{}
	)
	buf := make([]byte, 64<<10)
	for len(out) < maxReplies && size < maxReplyBytes {
		n, from, err := conn.ReadFromUDPAddrPort(buf)
		if err != nil {
			break // deadline or cancellation
		}
		sender := from.Addr().Unmap()
		if count[sender] >= maxRepliesPerSender {
			continue
		}
		count[sender]++
		size += n
		out = append(out, packet{from: sender, data: append([]byte(nil), buf[:n]...)})
	}
	return out, nil
}
