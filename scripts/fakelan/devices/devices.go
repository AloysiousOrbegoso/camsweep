// Package devices imitates devices on a home network: a camera, a printer and
// a router. It exists for tests and for the network-namespace rig in
// scripts/fakelan. Every imitation only answers; nothing here streams video.
package devices

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/ipv4"
)

// Config says where an imitation device listens.
type Config struct {
	IP       string // address to bind and to advertise in UPnP LOCATION, e.g. "10.77.0.20"
	HTTPPort int    // 0 picks a free port
	RTSPPort int    // camera only; 0 picks a free port
	// Iface, when set, also starts the multicast answers (SSDP on 1900,
	// WS-Discovery on 3702) bound to all addresses and joined on that interface.
	Iface string
}

// Server is a running imitation device.
type Server struct {
	HTTPPort, RTSPPort int
	closers            []func()
}

// Close stops every listener.
func (s *Server) Close() {
	for _, c := range s.closers {
		c()
	}
}

const (
	cameraHTML  = "<html><head><title>IP Camera</title></head><body>Live view</body></html>"
	printerHTML = "<html><head><title>LaserJet Printer Status</title></head></html>"
	routerHTML  = "<html><head><title>Home Router Login</title></head></html>"
)

func description(deviceType, name, maker, model string) string {
	return `<?xml version="1.0"?><root xmlns="urn:schemas-upnp-org:device-1-0"><device>` +
		"<deviceType>" + deviceType + "</deviceType><friendlyName>" + name + "</friendlyName>" +
		"<manufacturer>" + maker + "</manufacturer><modelName>" + model + "</modelName></device></root>"
}

// Camera imitates a network camera: web page, RTSP OPTIONS, ONVIF and SSDP.
func Camera(c Config) (*Server, error) {
	s := &Server{}
	if err := s.serveHTTP(c, cameraHTML, description("urn:schemas-upnp-org:device:Basic:1", "Camera", "Hikvision", "DS-2CD")); err != nil {
		return nil, err
	}
	if err := s.serveRTSP(c); err != nil {
		s.Close()
		return nil, err
	}
	if c.Iface != "" {
		const match = `<?xml version="1.0" encoding="UTF-8"?>` +
			`<s:Envelope xmlns:s="http://www.w3.org/2003/05/soap-envelope"` +
			` xmlns:d="http://schemas.xmlsoap.org/ws/2005/04/discovery">` +
			`<s:Body><d:ProbeMatches><d:ProbeMatch>` +
			`<d:Types>dn:NetworkVideoTransmitter</d:Types>` +
			`<d:Scopes>onvif://www.onvif.org/name/FakeCam</d:Scopes>` +
			`</d:ProbeMatch></d:ProbeMatches></s:Body></s:Envelope>`
		if err := s.serveMulticast(c, 3702, "NetworkVideoTransmitter", match); err != nil {
			s.Close()
			return nil, err
		}
		if err := s.serveSSDP(c); err != nil {
			s.Close()
			return nil, err
		}
	}
	return s, nil
}

// Printer imitates a network printer: web page and SSDP (UPnP printer).
func Printer(c Config) (*Server, error) {
	s := &Server{}
	if err := s.serveHTTP(c, printerHTML, description("urn:schemas-upnp-org:device:Printer:1", "Office Printer", "Hewlett Packard", "LaserJet")); err != nil {
		return nil, err
	}
	if c.Iface != "" {
		if err := s.serveSSDP(c); err != nil {
			s.Close()
			return nil, err
		}
	}
	return s, nil
}

// Router imitates a home router: a web login page only.
func Router(c Config) (*Server, error) {
	s := &Server{}
	if err := s.serveHTTP(c, routerHTML, ""); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Server) serveHTTP(c Config, page, desc string) error {
	l, err := net.Listen("tcp4", net.JoinHostPort(c.IP, strconv.Itoa(c.HTTPPort)))
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/desc.xml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/xml")
		_, _ = w.Write([]byte(desc))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(page))
	})
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = srv.Serve(l) }()
	s.HTTPPort = l.Addr().(*net.TCPAddr).Port
	s.closers = append(s.closers, func() { _ = srv.Close() })
	return nil
}

// serveRTSP answers OPTIONS and nothing else: there is no stream to open.
func (s *Server) serveRTSP(c Config) error {
	l, err := net.Listen("tcp4", net.JoinHostPort(c.IP, strconv.Itoa(c.RTSPPort)))
	if err != nil {
		return err
	}
	s.RTSPPort = l.Addr().(*net.TCPAddr).Port
	s.closers = append(s.closers, func() { _ = l.Close() })
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
				r := bufio.NewReader(conn)
				for first := true; ; first = false {
					line, err := r.ReadString('\n')
					if err != nil || (first && !strings.HasPrefix(line, "OPTIONS ")) {
						return
					}
					if strings.TrimSpace(line) == "" {
						break
					}
				}
				_, _ = conn.Write([]byte("RTSP/1.0 200 OK\r\nCSeq: 1\r\nPublic: OPTIONS, DESCRIBE\r\n\r\n"))
			}()
		}
	}()
	return nil
}

// serveSSDP answers M-SEARCH with a LOCATION pointing at this device's /desc.xml.
func (s *Server) serveSSDP(c Config) error {
	reply := fmt.Sprintf("HTTP/1.1 200 OK\r\nCACHE-CONTROL: max-age=60\r\nLOCATION: http://%s:%d/desc.xml\r\n"+
		"SERVER: FakeOS UPnP/1.0 fakedev/1.0\r\nST: upnp:rootdevice\r\nUSN: uuid:fakelan-%s::upnp:rootdevice\r\n\r\n",
		c.IP, s.HTTPPort, c.IP)
	return s.serveMulticast(c, 1900, "M-SEARCH", reply)
}

// serveMulticast joins the SSDP/WS-Discovery group on c.Iface and answers any
// datagram containing trigger with reply, straight back to the sender.
func (s *Server) serveMulticast(c Config, port int, trigger, reply string) error {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{Port: port})
	if err != nil {
		return err
	}
	ifi, err := net.InterfaceByName(c.Iface)
	if err != nil {
		conn.Close()
		return err
	}
	if err := ipv4.NewPacketConn(conn).JoinGroup(ifi, &net.UDPAddr{IP: net.IPv4(239, 255, 255, 250)}); err != nil {
		conn.Close()
		return err
	}
	s.closers = append(s.closers, func() { _ = conn.Close() })
	go func() {
		buf := make([]byte, 8<<10)
		for {
			n, from, err := conn.ReadFromUDPAddrPort(buf)
			if err != nil {
				return
			}
			if strings.Contains(string(buf[:n]), trigger) {
				_, _ = conn.WriteToUDPAddrPort([]byte(reply), from)
			}
		}
	}()
	return nil
}
