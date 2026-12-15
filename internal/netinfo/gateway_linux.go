package netinfo

import (
	"fmt"
	"net"
	"net/netip"
	"os"
)

func defaultGateway(iface *net.Interface) (netip.Addr, error) {
	f, err := os.Open("/proc/net/route")
	if err != nil {
		return netip.Addr{}, fmt.Errorf("reading routing table: %w", err)
	}
	defer f.Close()
	return parseProcNetRoute(f, iface.Name)
}
