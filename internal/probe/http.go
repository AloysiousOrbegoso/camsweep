package probe

import (
	"bytes"
	"context"
	"crypto/tls"
	"html"
	"io"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// HTTPInfo is what one GET / revealed.
type HTTPInfo struct {
	Port        int    `json:"port"`
	TLS         bool   `json:"tls"`
	Status      int    `json:"status"`
	Server      string `json:"server,omitempty"`
	Title       string `json:"title,omitempty"`
	Realm       string `json:"auth_realm,omitempty"`
	Location    string `json:"redirect,omitempty"` // recorded, never followed
	CertSubject string `json:"cert_subject,omitempty"`
	CertIssuer  string `json:"cert_issuer,omitempty"`
}

const (
	maxBody    = 64 << 10
	maxHeaders = 64 << 10
)

// NewLocalHTTPClient returns a client for talking to devices on the local network:
// no proxy (a proxy would send local traffic off the machine), no redirects,
// self-signed certificates accepted (devices rarely have real ones), no keep-alive.
func NewLocalHTTPClient(timeout time.Duration) *http.Client {
	dialer := &net.Dialer{Timeout: timeout}
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			Proxy:       nil,
			DialContext: dialer.DialContext,
			// Devices on a LAN almost always use self-signed certificates. CamSweep only
			// reads the certificate's names to identify the device; it sends nothing
			// secret and trusts nothing the device says.
			TLSClientConfig:     &tls.Config{InsecureSkipVerify: true},
			TLSHandshakeTimeout: timeout,
			DisableKeepAlives:   true,
			// The default allows 10 MiB per device.
			MaxResponseHeaderBytes: maxHeaders,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// fetchHTTP sends one GET / and records the response. It never submits forms or
// credentials and never follows redirects.
func fetchHTTP(ctx context.Context, client *http.Client, host string, port int, useTLS bool) (HTTPInfo, error) {
	scheme := "http"
	if useTLS {
		scheme = "https"
	}
	info := HTTPInfo{Port: port, TLS: useTLS}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		scheme+"://"+net.JoinHostPort(host, strconv.Itoa(port))+"/", nil)
	if err != nil {
		return info, err
	}
	req.Header.Set("User-Agent", "camsweep")
	resp, err := client.Do(req)
	if err != nil {
		return info, err
	}
	defer resp.Body.Close()
	var body []byte
	// After "101 Switching Protocols" the body is the raw connection, which the
	// client timeout no longer closes: reading it could block forever.
	if resp.StatusCode != http.StatusSwitchingProtocols {
		body, _ = io.ReadAll(io.LimitReader(resp.Body, maxBody))
	}

	info.Status = resp.StatusCode
	info.Server = clean(resp.Header.Get("Server"))
	info.Realm = clean(authRealm(resp.Header.Get("WWW-Authenticate")))
	info.Location = clean(resp.Header.Get("Location"))
	info.Title = pageTitle(body)
	if resp.TLS != nil && len(resp.TLS.PeerCertificates) > 0 {
		c := resp.TLS.PeerCertificates[0]
		info.CertSubject = clean(c.Subject.String())
		info.CertIssuer = clean(c.Issuer.String())
	}
	return info, nil
}

var titleRE = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

// pageTitle extracts the <title> of an HTML page. Cheap cameras often serve GBK
// or other legacy encodings; bytes that are not valid UTF-8 are dropped.
func pageTitle(body []byte) string {
	m := titleRE.FindSubmatch(body)
	if m == nil {
		return ""
	}
	return clean(html.UnescapeString(string(m[1])))
}

var realmRE = regexp.MustCompile(`(?i)realm\s*=\s*(?:"([^"]*)"|([^\s,]+))`)

func authRealm(h string) string {
	m := realmRE.FindStringSubmatch(h)
	if m == nil {
		return ""
	}
	if m[1] != "" {
		return m[1]
	}
	return m[2]
}

// clean makes device-supplied text safe to show: valid UTF-8, no control or
// bidi-override characters, single spaces, at most 200 characters.
func clean(s string) string {
	s = strings.ToValidUTF8(s, "")
	var b bytes.Buffer
	for _, r := range s {
		// C0 and C1 controls drive terminals; bidi overrides reorder what is shown.
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			r = ' '
		}
		b.WriteRune(r)
	}
	s = strings.Join(strings.Fields(b.String()), " ")
	if r := []rune(s); len(r) > 200 {
		s = string(r[:200]) + "…"
	}
	return s
}
