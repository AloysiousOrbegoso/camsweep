package probe

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

var testDevice = netip.MustParseAddr("192.168.1.20")

// ptrReply builds the reply to query. edit, if set, changes it before packing.
func ptrReply(t *testing.T, query []byte, target string, edit func(*dnsmessage.Message)) []byte {
	t.Helper()
	var q dnsmessage.Message
	if err := q.Unpack(query); err != nil {
		t.Error(err)
		return nil
	}
	m := dnsmessage.Message{
		Header:    dnsmessage.Header{ID: q.ID, Response: true},
		Questions: q.Questions,
		Answers: []dnsmessage.Resource{{
			Header: dnsmessage.ResourceHeader{Name: q.Questions[0].Name, Type: dnsmessage.TypePTR, Class: dnsmessage.ClassINET, TTL: 60},
			Body:   &dnsmessage.PTRResource{PTR: dnsmessage.MustNewName(target)},
		}},
	}
	if edit != nil {
		edit(&m)
	}
	b, err := m.Pack()
	if err != nil {
		t.Error(err)
	}
	return b
}

// fakeDNS answers each query on loopback with the datagrams reply returns, and
// gives back a resolver pointed at it plus a count of the queries received.
func fakeDNS(t *testing.T, reply func(query []byte) [][]byte) (*ReverseDNS, *atomic.Int32) {
	t.Helper()
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Skipf("cannot listen on loopback: %v", err)
	}
	var count atomic.Int32
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 1500)
		for {
			n, from, err := conn.ReadFromUDPAddrPort(buf)
			if err != nil {
				return
			}
			count.Add(1)
			for _, out := range reply(buf[:n]) {
				_, _ = conn.WriteToUDPAddrPort(out, from)
			}
		}
	}()
	t.Cleanup(func() {
		conn.Close()
		<-done
	})
	r := &ReverseDNS{
		server:  conn.LocalAddr().(*net.UDPAddr).AddrPort(),
		subnet:  netip.MustParsePrefix("192.168.1.0/24"),
		timeout: 500 * time.Millisecond,
	}
	return r, &count
}

func TestReverseDNSLookup(t *testing.T) {
	r, _ := fakeDNS(t, func(q []byte) [][]byte {
		var m dnsmessage.Message
		if err := m.Unpack(q); err != nil {
			t.Error(err)
			return nil
		}
		if m.RecursionDesired {
			t.Error("query asks the router to recurse")
		}
		if got := m.Questions[0].Name.String(); got != "20.1.168.192.in-addr.arpa." {
			t.Errorf("question = %q", got)
		}
		return [][]byte{ptrReply(t, q, "ipcam-42.lan.", nil)}
	})
	name, err := r.Lookup(context.Background(), testDevice)
	if err != nil || name != "ipcam-42.lan" {
		t.Fatalf("got %q, %v", name, err)
	}
}

func TestReverseDNSBadReplies(t *testing.T) {
	tests := map[string]struct {
		target string
		edit   func(*dnsmessage.Message)
		raw    []byte
	}{
		"wrong ID":       {edit: func(m *dnsmessage.Message) { m.ID++ }},
		"not a response": {edit: func(m *dnsmessage.Message) { m.Response = false }},
		"other question": {edit: func(m *dnsmessage.Message) {
			m.Questions[0].Name = dnsmessage.MustNewName("9.1.168.192.in-addr.arpa.")
		}},
		"no question": {edit: func(m *dnsmessage.Message) { m.Questions = nil }},
		"NXDOMAIN":    {edit: func(m *dnsmessage.Message) { m.RCode = dnsmessage.RCodeNameError }},
		"no answers":  {edit: func(m *dnsmessage.Message) { m.Answers = nil }},
		"answer for another name": {edit: func(m *dnsmessage.Message) {
			m.Answers[0].Header.Name = dnsmessage.MustNewName("9.1.168.192.in-addr.arpa.")
		}},
		"escape sequence":  {target: "cam\x1b[31m.lan."},
		"8-bit CSI":        {target: "cam\u009b31m.lan."},
		"root name":        {target: "."},
		"garbage":          {raw: []byte("not dns at all")},
		"empty":            {raw: []byte{}},
		"truncated header": {raw: []byte{0, 1, 2}},
	}
	for label, tt := range tests {
		t.Run(label, func(t *testing.T) {
			r, _ := fakeDNS(t, func(q []byte) [][]byte {
				if tt.raw != nil {
					return [][]byte{tt.raw}
				}
				target := tt.target
				if target == "" {
					target = "ipcam.lan."
				}
				return [][]byte{ptrReply(t, q, target, tt.edit)}
			})
			r.timeout = 100 * time.Millisecond
			if name, err := r.Lookup(context.Background(), testDevice); err == nil || name != "" {
				t.Fatalf("got %q, %v; want an error", name, err)
			}
		})
	}
}

func TestReverseDNSCutShortRecord(t *testing.T) {
	r, _ := fakeDNS(t, func(q []byte) [][]byte {
		b := ptrReply(t, q, "ipcam.lan.", nil)
		return [][]byte{b[:len(b)-4]}
	})
	if name, err := r.Lookup(context.Background(), testDevice); !errors.Is(err, errNoName) {
		t.Fatalf("got %q, %v", name, err)
	}
}

func TestReverseDNSSkipsStrayReply(t *testing.T) {
	r, _ := fakeDNS(t, func(q []byte) [][]byte {
		return [][]byte{
			ptrReply(t, q, "wrong.lan.", func(m *dnsmessage.Message) { m.ID++ }),
			ptrReply(t, q, "right.lan.", nil),
		}
	})
	name, err := r.Lookup(context.Background(), testDevice)
	if err != nil || name != "right.lan" {
		t.Fatalf("got %q, %v", name, err)
	}
}

func TestReverseDNSGivesUpOnSilentRouter(t *testing.T) {
	r, count := fakeDNS(t, func([]byte) [][]byte { return nil })
	r.timeout = 50 * time.Millisecond
	for range reverseDNSGiveUp + 5 {
		if _, err := r.Lookup(context.Background(), testDevice); err == nil {
			t.Fatal("want an error")
		}
	}
	// Close enough: the datagrams are already queued on loopback.
	time.Sleep(50 * time.Millisecond)
	if got := count.Load(); got != reverseDNSGiveUp {
		t.Errorf("router was asked %d times, want %d", got, reverseDNSGiveUp)
	}
}

func TestReverseDNSKeepsAskingAfterAReply(t *testing.T) {
	var seen atomic.Int32
	r, _ := fakeDNS(t, func(q []byte) [][]byte {
		if seen.Add(1) > 1 {
			return nil
		}
		return [][]byte{ptrReply(t, q, "router.lan.", nil)}
	})
	if _, err := r.Lookup(context.Background(), testDevice); err != nil {
		t.Fatal(err)
	}
	r.timeout = 20 * time.Millisecond
	for range reverseDNSGiveUp + 1 {
		_, _ = r.Lookup(context.Background(), testDevice)
	}
	if r.dead.Load() {
		t.Error("gave up on a router that had answered")
	}
}

func TestReverseDNSContext(t *testing.T) {
	r, _ := fakeDNS(t, func([]byte) [][]byte { return nil })
	r.timeout = 10 * time.Second

	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	start := time.Now()
	_, err := r.Lookup(ctx, testDevice)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("got %v, want context.Canceled", err)
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("cancel took %v", d)
	}

	ctx, cancel = context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start = time.Now()
	if _, err := r.Lookup(ctx, testDevice); err == nil {
		t.Error("want an error")
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("deadline took %v", d)
	}
	if r.silent.Load() > 1 || r.dead.Load() {
		t.Error("an ended scan was blamed on the router")
	}
}

func TestReverseDNSOnlyLocalAddresses(t *testing.T) {
	r, count := fakeDNS(t, func([]byte) [][]byte { return nil })
	for _, a := range []string{"8.8.8.8", "192.168.2.20", "fe80::1"} {
		if _, err := r.Lookup(context.Background(), netip.MustParseAddr(a)); !errors.Is(err, errNoReverseDNS) {
			t.Errorf("%s: got %v", a, err)
		}
	}
	if count.Load() != 0 {
		t.Error("an off-subnet address was sent")
	}
}

func TestNewReverseDNS(t *testing.T) {
	subnet := netip.MustParsePrefix("192.168.1.0/24")
	own := []netip.Addr{netip.MustParseAddr("192.168.1.10")}

	r := NewReverseDNS(netip.MustParseAddr("192.168.1.1"), subnet, own)
	if r == nil || r.server.String() != "192.168.1.1:53" {
		t.Fatalf("local gateway: got %+v", r)
	}
	for label, gw := range map[string]netip.Addr{
		"unknown":       {},
		"off subnet":    netip.MustParseAddr("10.0.0.1"),
		"public":        netip.MustParseAddr("8.8.8.8"),
		"this computer": own[0],
		"IPv6":          netip.MustParseAddr("fe80::1"),
	} {
		if NewReverseDNS(gw, subnet, own) != nil {
			t.Errorf("%s gateway: want reverse DNS skipped", label)
		}
	}
	var none *ReverseDNS
	if _, err := none.Lookup(context.Background(), testDevice); !errors.Is(err, errNoReverseDNS) {
		t.Errorf("nil resolver: got %v", err)
	}
}
