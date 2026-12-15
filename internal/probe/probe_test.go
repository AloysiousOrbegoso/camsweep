package probe

import (
	"bufio"
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"strings"
	"testing"
)

func TestPageTitle(t *testing.T) {
	tests := map[string]string{
		"<html><head><title>IPCAM</title></head>":              "IPCAM",
		"<HTML><TITLE lang=en>\n  NVR   Login\n</TITLE>":       "NVR Login",
		"<title>Caf&eacute; &amp; Cam</title>":                 "Café & Cam",
		"<title>\xc9\xe3\xcf\xf1\xbb\xfa WEB</title>":          "WEB", // GBK bytes are dropped
		"<html><body>no title</body></html>":                   "",
		"<title>" + strings.Repeat("x", 300) + "</title>":      strings.Repeat("x", 200) + "…",
		"<title>tab\tand\x00null</title><title>second</title>": "tab and null",
	}
	for in, want := range tests {
		if got := pageTitle([]byte(in)); got != want {
			t.Errorf("pageTitle(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAuthRealm(t *testing.T) {
	tests := map[string]string{
		`Basic realm="IP Camera"`:                 "IP Camera",
		`Digest realm="DS-2CD2042WD", qop="auth"`: "DS-2CD2042WD",
		`Basic realm=NVR`:                         "NVR",
		`Bearer`:                                  "",
	}
	for in, want := range tests {
		if got := authRealm(in); got != want {
			t.Errorf("authRealm(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseRTSPResponse(t *testing.T) {
	f, err := os.Open("../../testdata/probe/rtsp_options_200.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	got, err := parseRTSPResponse(f)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != 200 || got.Server != "Rtsp Server/3.0" || !strings.Contains(got.Public, "DESCRIBE") {
		t.Errorf("got %+v", got)
	}

	got, err = parseRTSPResponse(strings.NewReader("RTSP/1.0 401 Unauthorized\r\nCSeq: 1\r\n\r\n"))
	if err != nil || got.Status != 401 {
		t.Errorf("401: got %+v, %v", got, err)
	}
	if _, err := parseRTSPResponse(strings.NewReader("HTTP/1.1 400 Bad Request\r\n\r\n")); err == nil {
		t.Error("HTTP reply accepted as RTSP")
	}
}

func TestParsePorts(t *testing.T) {
	specs, err := LoadPorts()
	if err != nil {
		t.Fatal(err)
	}
	if len(specs) < 15 {
		t.Errorf("only %d ports in ports.yaml", len(specs))
	}
	if _, err := parsePorts([]byte("ports: [{port: 1, proto: ssh}]")); err == nil {
		t.Error("unknown proto accepted")
	}
	if _, err := parsePorts([]byte("ports: [{port: 80, proto: http}, {port: 80, proto: tcp}]")); err == nil {
		t.Error("duplicate port accepted")
	}
}

// fakeRTSP answers OPTIONS like a camera and fails the test on any other method.
func fakeRTSP(t *testing.T) (port int, stop func()) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				line, err := bufio.NewReader(c).ReadString('\n')
				if err != nil {
					return // a plain port check: connect and close
				}
				if !strings.HasPrefix(line, "OPTIONS ") {
					t.Errorf("RTSP server received %q; only OPTIONS is allowed", line)
					return
				}
				c.Write([]byte("RTSP/1.0 200 OK\r\nCSeq: 1\r\nServer: FakeCam RTSP\r\nPublic: OPTIONS, DESCRIBE, PLAY\r\n\r\n"))
			}()
		}
	}()
	return ln.Addr().(*net.TCPAddr).Port, func() { ln.Close() }
}

func TestProbeLoopback(t *testing.T) {
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		w.Header().Set("Server", "Boa/0.94.14rc21")
		w.Write([]byte("<html><title>IP Camera</title></html>"))
	}))
	defer web.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			t.Errorf("redirect was followed to %s", r.URL)
		}
		http.Redirect(w, r, "/login.html", http.StatusFound)
	}))
	defer redirect.Close()
	secure := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("WWW-Authenticate", `Digest realm="NVR", qop="auth"`)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer secure.Close()
	rtspPort, stop := fakeRTSP(t)
	defer stop()
	closed, _ := net.Listen("tcp4", "127.0.0.1:0")
	closedPort := closed.Addr().(*net.TCPAddr).Port
	closed.Close()

	port := func(s *httptest.Server) int { return s.Listener.Addr().(*net.TCPAddr).Port }
	p := &Prober{Ports: []PortSpec{
		{Port: port(web), Proto: ProtoHTTP},
		{Port: port(redirect), Proto: ProtoHTTP},
		{Port: port(secure), Proto: ProtoHTTPS},
		{Port: rtspPort, Proto: ProtoRTSP},
		{Port: closedPort, Proto: ProtoTCP},
	}}
	res := p.Probe(context.Background(), netip.MustParseAddr("127.0.0.1"))

	if len(res.OpenPorts) != 4 {
		t.Errorf("open ports = %v, want 4 (closed port %d excluded)", res.OpenPorts, closedPort)
	}
	byPort := map[int]HTTPInfo{}
	for _, h := range res.HTTP {
		byPort[h.Port] = h
	}
	if h := byPort[port(web)]; h.Title != "IP Camera" || h.Server != "Boa/0.94.14rc21" || h.Status != 200 {
		t.Errorf("web: %+v", h)
	}
	if h := byPort[port(redirect)]; h.Status != http.StatusFound || h.Location != "/login.html" {
		t.Errorf("redirect: %+v", h)
	}
	if h := byPort[port(secure)]; !h.TLS || h.Realm != "NVR" || h.Status != 401 || h.CertSubject == "" {
		t.Errorf("tls: %+v", h)
	}
	if len(res.RTSP) != 1 || res.RTSP[0].Server != "FakeCam RTSP" || res.RTSP[0].Status != 200 {
		t.Errorf("rtsp: %+v", res.RTSP)
	}
}

func TestLocalHTTPClientIgnoresProxy(t *testing.T) {
	t.Setenv("HTTP_PROXY", "http://192.0.2.1:3128")
	t.Setenv("HTTPS_PROXY", "http://192.0.2.1:3128")
	tr := NewLocalHTTPClient(0).Transport.(*http.Transport)
	if tr.Proxy != nil {
		t.Error("local client must not use a proxy")
	}
}
