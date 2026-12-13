package probe

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"net"
	"net/netip"
	"strings"
	"time"
)

// nodeStatusRequest builds a NetBIOS node status (NBSTAT) query for "*".
func nodeStatusRequest(id uint16) []byte {
	b := make([]byte, 0, 50)
	b = binary.BigEndian.AppendUint16(b, id)
	b = append(b, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0) // flags 0, 1 question
	b = append(b, 0x20)                         // encoded name length
	name := [16]byte{'*'}
	for _, c := range name {
		b = append(b, 'A'+c>>4, 'A'+c&0x0f)
	}
	b = append(b, 0)          // end of name
	b = append(b, 0x00, 0x21) // type NBSTAT
	b = append(b, 0x00, 0x01) // class IN
	return b
}

var errNotNodeStatus = errors.New("not a NetBIOS node status response")

// parseNodeStatus returns the device's workstation name (the first unique name
// with suffix 0x00) from a node status response.
func parseNodeStatus(resp []byte, id uint16) (string, error) {
	if len(resp) < 12 || binary.BigEndian.Uint16(resp) != id || resp[2]&0x80 == 0 {
		return "", errNotNodeStatus
	}
	if binary.BigEndian.Uint16(resp[6:8]) == 0 { // no answers
		return "", errNotNodeStatus
	}
	off := 12
	// The answer name is either a full encoded name or a compression pointer.
	switch {
	case off < len(resp) && resp[off]&0xc0 == 0xc0:
		off += 2
	default:
		for off < len(resp) && resp[off] != 0 {
			off += int(resp[off]) + 1
		}
		off++ // terminating zero
	}
	off += 2 + 2 + 4 // type, class, TTL
	if off+3 > len(resp) {
		return "", errNotNodeStatus
	}
	off += 2 // RDLENGTH
	count := int(resp[off])
	off++
	for i := 0; i < count && off+18 <= len(resp); i++ {
		entry := resp[off : off+18]
		off += 18
		suffix, flags := entry[15], binary.BigEndian.Uint16(entry[16:18])
		const group = 0x8000
		if suffix == 0x00 && flags&group == 0 {
			if name := cleanName(entry[:15]); name != "" {
				return name, nil
			}
		}
	}
	return "", errNotNodeStatus
}

func cleanName(b []byte) string {
	s := strings.TrimRight(string(b), " \x00")
	for _, r := range s {
		if r < 0x20 || r > 0x7e {
			return ""
		}
	}
	return s
}

// NetBIOSName asks addr for its NetBIOS name with one unicast UDP packet.
// Windows PCs and many NAS boxes answer; most cameras do not.
func NetBIOSName(ctx context.Context, addr netip.Addr, timeout time.Duration) (string, error) {
	d := net.Dialer{Timeout: timeout}
	conn, err := d.DialContext(ctx, "udp4", netip.AddrPortFrom(addr, 137).String())
	if err != nil {
		return "", err
	}
	defer conn.Close()
	deadline := time.Now().Add(timeout)
	if dl, ok := ctx.Deadline(); ok && dl.Before(deadline) {
		deadline = dl
	}
	_ = conn.SetDeadline(deadline)
	stop := context.AfterFunc(ctx, func() { _ = conn.SetDeadline(time.Now()) })
	defer stop()

	var idb [2]byte
	_, _ = rand.Read(idb[:])
	id := binary.BigEndian.Uint16(idb[:])
	if _, err := conn.Write(nodeStatusRequest(id)); err != nil {
		return "", err
	}
	buf := make([]byte, 1500)
	n, err := conn.Read(buf)
	if err != nil {
		return "", err
	}
	return parseNodeStatus(buf[:n], id)
}
