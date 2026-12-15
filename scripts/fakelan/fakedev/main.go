// Command fakedev runs one imitation device (see ../devices). The rig starts it
// inside a network namespace: ip netns exec fl-cam fakedev -role camera ...
package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/AloysiousOrbegoso/camsweep/scripts/fakelan/devices"
)

func main() {
	role := flag.String("role", "", "camera, printer or router")
	ip := flag.String("ip", "", "IPv4 address to listen on")
	iface := flag.String("iface", "", "interface for multicast answers (SSDP, WS-Discovery)")
	httpPort := flag.Int("http", 80, "web port")
	rtspPort := flag.Int("rtsp", 554, "RTSP port (camera)")
	flag.Parse()

	cfg := devices.Config{IP: *ip, Iface: *iface, HTTPPort: *httpPort, RTSPPort: *rtspPort}
	var (
		s   *devices.Server
		err error
	)
	switch *role {
	case "camera":
		s, err = devices.Camera(cfg)
	case "printer":
		s, err = devices.Printer(cfg)
	case "router":
		s, err = devices.Router(cfg)
	default:
		log.Fatalf("unknown -role %q", *role)
	}
	if err != nil {
		log.Fatal(err)
	}
	defer s.Close()
	log.Printf("%s up on %s (http %d)", *role, *ip, s.HTTPPort)
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig
}
