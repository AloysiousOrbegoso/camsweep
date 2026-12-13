package probe

import (
	"context"
	"encoding/hex"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"
)

func fixtureFile(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("../../testdata/probe/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// fixtureHex decodes a hex fixture; '#' starts a comment.
func fixtureHex(t *testing.T, name string) []byte {
	t.Helper()
	var digits strings.Builder
	for _, line := range strings.Split(string(fixtureFile(t, name)), "\n") {
		line, _, _ = strings.Cut(line, "#")
		digits.WriteString(strings.Join(strings.Fields(line), ""))
	}
	b, err := hex.DecodeString(digits.String())
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func fixtureShowable(t *testing.T, what, s string) {
	t.Helper()
	if !utf8.ValidString(s) || strings.ContainsFunc(s, unicode.IsControl) {
		t.Errorf("%s is not safe to show: %q", what, s)
	}
}

func TestFixtureNodeStatus(t *testing.T) {
	resp := fixtureHex(t, "netbios_node_status.hex")
	got, err := parseNodeStatus(resp, 0x1234)
	if err != nil || got != "EXAMPLE-NAS" {
		t.Fatalf("got %q, %v", got, err)
	}

	// Cut anywhere, the reply gives the right name or none.
	for n := range resp {
		if got, err := parseNodeStatus(resp[:n], 0x1234); got != "" && got != "EXAMPLE-NAS" || got == "" && err == nil {
			t.Errorf("cut to %d bytes: %q, %v", n, got, err)
		}
	}
}

func TestFixtureNodeStatusHostile(t *testing.T) {
	const id = 0x1234
	header := []byte{0x12, 0x34, 0x84, 0, 0, 0, 0, 1, 0, 0, 0, 0}
	with := func(rest ...byte) []byte { return append(append([]byte(nil), header...), rest...) }

	noAnswers := fixtureHex(t, "netbios_node_status.hex")
	noAnswers[7] = 0

	tests := map[string][]byte{
		"no answers":          noAnswers,
		"name label too long": with(0xff, 'a', 'b'),
		"unterminated name":   with(1, 'a', 1, 'b'),
		"pointer only":        with(0xc0, 0x0c),
		// 200 names claimed, none sent.
		"count too large": with(0xc0, 0x0c, 0, 0x21, 0, 1, 0, 0, 0, 0, 0, 1, 200),
	}
	for name, data := range tests {
		if got, err := parseNodeStatus(data, id); err == nil {
			t.Errorf("%s: accepted %q", name, got)
		}
	}
}

func TestFixtureRTSPResponse(t *testing.T) {
	got, err := parseRTSPResponse(strings.NewReader(string(fixtureFile(t, "rtsp_options_401.txt"))))
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != 401 || got.Server != "Example RTSP Server" || got.Public != "" {
		t.Errorf("got %+v", got)
	}

	// A status line alone, even with the connection closed right after it.
	for _, in := range []string{"RTSP/1.0 200 OK\r\n", "RTSP/1.0 200\r\n\r\n", "RTSP/1.0 200 OK"} {
		if got, err := parseRTSPResponse(strings.NewReader(in)); err != nil || got.Status != 200 {
			t.Errorf("%q: got %+v, %v", in, got, err)
		}
	}
	for _, in := range []string{"", "RTSP/1.0", "RTSP/1.0 \r\n\r\n", "RTSP/1.0 OK\r\n\r\n", "\x00\x01\x02\r\n"} {
		if got, err := parseRTSPResponse(strings.NewReader(in)); err == nil {
			t.Errorf("%q accepted: %+v", in, got)
		}
	}
}

func TestFixtureRTSPResponseOversized(t *testing.T) {
	// A status line longer than the read limit, and endless headers.
	long := "RTSP/1.0 200 " + strings.Repeat("x", 1<<20)
	if got, err := parseRTSPResponse(strings.NewReader(long)); err == nil && got.Status != 200 {
		t.Errorf("long status line: %+v", got)
	}
	headers := "RTSP/1.0 200 OK\r\nServer: a\x1b[2J" + strings.Repeat("b", 1000) + "\r\n" +
		strings.Repeat("X-Pad: y\r\n", 100_000)
	r := strings.NewReader(headers)
	got, err := parseRTSPResponse(r)
	if err != nil || got.Status != 200 {
		t.Fatalf("got %+v, %v", got, err)
	}
	fixtureShowable(t, "server", got.Server)
	if utf8.RuneCountInString(got.Server) > 300 {
		t.Errorf("server not shortened: %d characters", utf8.RuneCountInString(got.Server))
	}
	if r.Len() == 0 {
		t.Error("read the whole reply; expected a size limit")
	}
}

func TestFixtureHTTPPageGBK(t *testing.T) {
	page := fixtureHex(t, "http_title_gbk.hex")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=gb2312")
		w.Header().Set("Server", "thttpd/2.25b")
		w.Write(page)
	}))
	defer srv.Close()
	got := fixtureFetch(t, srv)
	// How the Chinese part is handled is open; the Latin part must survive.
	fixtureShowable(t, "title", got.Title)
	if !strings.Contains(got.Title, "IPCamera & NVR") || got.Server != "thttpd/2.25b" {
		t.Errorf("got %+v", got)
	}
}

func TestFixtureHTTPPageEndless(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("<title>Stream</title>"))
		chunk := []byte(strings.Repeat("x", 32<<10))
		for r.Context().Err() == nil {
			if _, err := w.Write(chunk); err != nil {
				return
			}
		}
	}))
	defer srv.Close()
	start := time.Now()
	got := fixtureFetch(t, srv)
	if got.Title != "Stream" {
		t.Errorf("got %+v", got)
	}
	// The client's timeout is 20s; only the size limit can finish sooner.
	if d := time.Since(start); d > 15*time.Second {
		t.Errorf("took %v", d)
	}
}

func fixtureFetch(t *testing.T, srv *httptest.Server) HTTPInfo {
	t.Helper()
	addr := srv.Listener.Addr().(*net.TCPAddr)
	info, err := fetchHTTP(context.Background(), NewLocalHTTPClient(20*time.Second), "127.0.0.1", addr.Port, false)
	if err != nil {
		t.Fatal(err)
	}
	return info
}
