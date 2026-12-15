package probe

import (
	"encoding/binary"
	"strings"
	"testing"
)

// nodeStatusResponse builds a response the way Windows does: a full encoded
// answer name, then the name table.
func nodeStatusResponse(id uint16, compressed bool, names ...[18]byte) []byte {
	req := nodeStatusRequest(id)
	b := binary.BigEndian.AppendUint16(nil, id)
	b = append(b, 0x84, 0x00, 0, 0, 0, 1, 0, 0, 0, 0) // response, authoritative; 1 answer
	if compressed {
		b = append(b, 0xc0, 0x0c)
	} else {
		b = append(b, req[12:12+34]...) // the encoded "*" name
	}
	b = append(b, 0x00, 0x21, 0x00, 0x01, 0, 0, 0, 0) // NBSTAT, IN, TTL 0
	rdata := []byte{byte(len(names))}
	for _, n := range names {
		rdata = append(rdata, n[:]...)
	}
	rdata = append(rdata, make([]byte, 46)...) // statistics
	b = binary.BigEndian.AppendUint16(b, uint16(len(rdata)))
	return append(b, rdata...)
}

func nbName(name string, suffix byte, group bool) [18]byte {
	var e [18]byte
	copy(e[:15], name+strings.Repeat(" ", 15))
	e[15] = suffix
	if group {
		e[16] = 0x80
	}
	e[17] = 0x04 // active
	return e
}

func TestParseNodeStatus(t *testing.T) {
	const id = 0x1234
	resp := nodeStatusResponse(id, false,
		nbName("WORKGROUP", 0x00, true), // group name comes first and must be skipped
		nbName("DESKTOP-EXAMPLE", 0x20, false),
		nbName("DESKTOP-EXAMPLE", 0x00, false),
	)
	got, err := parseNodeStatus(resp, id)
	if err != nil || got != "DESKTOP-EXAMPLE" {
		t.Errorf("full name: got %q, %v", got, err)
	}

	got, err = parseNodeStatus(nodeStatusResponse(id, true, nbName("NAS01", 0x00, false)), id)
	if err != nil || got != "NAS01" {
		t.Errorf("compressed name: got %q, %v", got, err)
	}

	if _, err := parseNodeStatus(resp, id+1); err == nil {
		t.Error("wrong transaction ID accepted")
	}
	if _, err := parseNodeStatus(nodeStatusRequest(id), id); err == nil {
		t.Error("a request was accepted as a response")
	}
	if _, err := parseNodeStatus(resp[:40], id); err == nil {
		t.Error("truncated response accepted")
	}
}

func TestNodeStatusRequest(t *testing.T) {
	req := nodeStatusRequest(0xabcd)
	if len(req) != 50 || string(req[13:15]) != "CK" || string(req[15:45]) != strings.Repeat("A", 30) {
		t.Errorf("bad request % x", req)
	}
}
