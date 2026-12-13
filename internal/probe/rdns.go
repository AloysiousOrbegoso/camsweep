package probe

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

// ReverseDNS looks up device names by asking the router, and only the router.
//
// The system resolver is never used: it may be a public or VPN resolver, and
// asking it would send local addresses off this computer.
type ReverseDNS struct {
	server  netip.AddrPort
	subnet  netip.Prefix
	timeout time.Duration

	replied atomic.Bool  // the router has answered at least once
	silent  atomic.Int32 // unanswered lookups
	dead    atomic.Bool  // stop asking
}

// After this many unanswered lookups, with no reply ever, the router is taken
// to have no DNS service and the rest of the scan stops asking it.
const reverseDNSGiveUp = 3

var (
	errNoReverseDNS = errors.New("reverse DNS is not available")
	errNotPTRReply  = errors.New("not a reply to this reverse DNS query")
	errNoName       = errors.New("no usable name")
)

// NewReverseDNS returns a resolver that queries gateway, or nil when reverse
// DNS must be skipped: the gateway is unknown, not on the local subnet, or is
// this computer (whose own DNS service could pass queries on to the internet).
func NewReverseDNS(gateway netip.Addr, subnet netip.Prefix, own []netip.Addr) *ReverseDNS {
	if !gateway.Is4() || !subnet.Contains(gateway) || gateway.IsLoopback() || slices.Contains(own, gateway) {
		return nil
	}
	return &ReverseDNS{server: netip.AddrPortFrom(gateway, 53), subnet: subnet, timeout: time.Second}
}

// Lookup returns the name the router has for addr. It is safe for concurrent
// use, and on a nil resolver it only returns an error.
func (r *ReverseDNS) Lookup(ctx context.Context, addr netip.Addr) (string, error) {
	if r == nil || r.dead.Load() || !addr.Is4() || !r.subnet.Contains(addr) {
		return "", errNoReverseDNS
	}
	d := net.Dialer{Timeout: r.timeout}
	conn, err := d.DialContext(ctx, "udp4", r.server.String())
	if err != nil {
		return "", err
	}
	defer conn.Close()
	defer context.AfterFunc(ctx, func() { conn.Close() })()
	deadline := time.Now().Add(r.timeout)
	if dl, ok := ctx.Deadline(); ok && dl.Before(deadline) {
		deadline = dl
	}
	_ = conn.SetDeadline(deadline)

	var idb [2]byte
	_, _ = rand.Read(idb[:])
	id := binary.BigEndian.Uint16(idb[:])
	q, question, err := ptrQuery(id, addr)
	if err != nil {
		return "", err
	}
	if _, err := conn.Write(q); err != nil {
		return "", r.failed(ctx, err)
	}
	buf := make([]byte, 1500)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			return "", r.failed(ctx, err)
		}
		name, err := parsePTRReply(buf[:n], id, question)
		if errors.Is(err, errNotPTRReply) {
			continue // stray or stale datagram: keep waiting for ours
		}
		r.replied.Store(true)
		return name, err
	}
}

// failed records a lookup that got no reply.
func (r *ReverseDNS) failed(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err() // the scan ended; this says nothing about the router
	}
	if r.replied.Load() {
		return err
	}
	var ne net.Error
	switch {
	case !errors.As(err, &ne) || !ne.Timeout():
		r.dead.Store(true) // refused or unreachable: nothing is listening
	case r.silent.Add(1) >= reverseDNSGiveUp:
		r.dead.Store(true)
	}
	return err
}

// ptrQuery builds the query for addr. Recursion is not requested: the router is
// asked for what it knows itself, not to look the address up elsewhere.
func ptrQuery(id uint16, addr netip.Addr) ([]byte, dnsmessage.Question, error) {
	a := addr.As4()
	q := dnsmessage.Question{Type: dnsmessage.TypePTR, Class: dnsmessage.ClassINET}
	name, err := dnsmessage.NewName(fmt.Sprintf("%d.%d.%d.%d.in-addr.arpa.", a[3], a[2], a[1], a[0]))
	if err != nil {
		return nil, q, err
	}
	q.Name = name
	msg := dnsmessage.Message{Header: dnsmessage.Header{ID: id}, Questions: []dnsmessage.Question{q}}
	b, err := msg.Pack()
	return b, q, err
}

// parsePTRReply returns the name in the reply to the query with this ID and
// question. It returns errNotPTRReply for anything that is not that reply.
func parsePTRReply(resp []byte, id uint16, question dnsmessage.Question) (string, error) {
	var p dnsmessage.Parser
	h, err := p.Start(resp)
	if err != nil || h.ID != id || !h.Response {
		return "", errNotPTRReply
	}
	qs, err := p.AllQuestions()
	if err != nil || len(qs) != 1 || qs[0].Type != question.Type || qs[0].Class != question.Class ||
		!strings.EqualFold(qs[0].Name.String(), question.Name.String()) {
		return "", errNotPTRReply
	}
	if h.RCode != dnsmessage.RCodeSuccess {
		return "", errNoName
	}
	for {
		rh, err := p.AnswerHeader()
		if err != nil {
			return "", errNoName // no more answers, or a damaged record
		}
		if rh.Type != dnsmessage.TypePTR || rh.Class != dnsmessage.ClassINET ||
			!strings.EqualFold(rh.Name.String(), question.Name.String()) {
			if err := p.SkipAnswer(); err != nil {
				return "", errNoName
			}
			continue
		}
		ptr, err := p.PTRResource()
		if err != nil {
			return "", errNoName
		}
		// The name is chosen by the device and printed to a terminal, so
		// only printable ASCII is accepted.
		if name := cleanName([]byte(strings.TrimSuffix(ptr.PTR.String(), "."))); name != "" {
			return name, nil
		}
		return "", errNoName
	}
}
