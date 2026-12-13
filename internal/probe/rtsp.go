package probe

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/textproto"
	"strconv"
	"strings"
	"time"
)

// RTSPInfo is what one RTSP OPTIONS request revealed.
type RTSPInfo struct {
	Port   int    `json:"port"`
	Status int    `json:"status"`
	Server string `json:"server,omitempty"`
	Public string `json:"methods,omitempty"` // methods the server says it supports
}

// optionsRTSP sends exactly one OPTIONS request. CamSweep never sends DESCRIBE,
// SETUP or PLAY, so no video is ever requested.
func optionsRTSP(ctx context.Context, host string, port int, timeout time.Duration) (RTSPInfo, error) {
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	d := net.Dialer{Timeout: timeout}
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return RTSPInfo{Port: port}, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))
	stop := context.AfterFunc(ctx, func() { _ = conn.SetDeadline(time.Now()) })
	defer stop()
	req := fmt.Sprintf("OPTIONS rtsp://%s/ RTSP/1.0\r\nCSeq: 1\r\nUser-Agent: camsweep\r\n\r\n", addr)
	if _, err := io.WriteString(conn, req); err != nil {
		return RTSPInfo{Port: port}, err
	}
	info, err := parseRTSPResponse(conn)
	info.Port = port
	return info, err
}

var errNotRTSP = errors.New("not an RTSP response")

// parseRTSPResponse reads an RTSP status line and headers.
func parseRTSPResponse(r io.Reader) (RTSPInfo, error) {
	tp := textproto.NewReader(bufio.NewReaderSize(io.LimitReader(r, 16<<10), 4096))
	line, err := tp.ReadLine()
	if err != nil {
		return RTSPInfo{}, err
	}
	proto, rest, ok := strings.Cut(line, " ")
	if !ok || !strings.HasPrefix(proto, "RTSP/") {
		return RTSPInfo{}, errNotRTSP
	}
	code, _, _ := strings.Cut(rest, " ")
	status, err := strconv.Atoi(code)
	if err != nil {
		return RTSPInfo{}, errNotRTSP
	}
	info := RTSPInfo{Status: status}
	hdr, err := tp.ReadMIMEHeader()
	if err != nil && len(hdr) == 0 {
		return info, nil // a status line alone is still an RTSP answer
	}
	info.Server = clean(hdr.Get("Server"))
	info.Public = clean(hdr.Get("Public"))
	return info, nil
}
