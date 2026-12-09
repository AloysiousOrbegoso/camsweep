package netinfo

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
)

// Info describes the network interface a scan runs on.
type Info struct {
	Interface string           // OS name of the interface (Windows: its friendly name)
	Index     int              // OS interface index
	MAC       net.HardwareAddr // this computer's hardware address on the interface
	Addr      netip.Addr       // this computer's IPv4 address
	Prefix    netip.Prefix     // the interface's IPv4 subnet, masked (e.g. 192.168.1.0/24)
	Gateway   netip.Addr       // default gateway; invalid if it could not be determined
}

// ErrNotLocal reports that the chosen interface is not a local Wi-Fi/Ethernet network
// (for example a VPN or tunnel), which CamSweep refuses to scan.
var ErrNotLocal = errors.New("not a local Wi-Fi or Ethernet network")

// probeAddr is a TEST-NET-1 address (RFC 5737). "Connecting" a UDP socket to it
// sends no packets; it only asks the OS which source address its routing table
// would use, which tells us the interface that holds the default route.
const probeAddr = "192.0.2.1:9"

// Detect finds the interface to scan. With ifaceName empty it uses the interface
// that holds the default route.
func Detect(ifaceName string) (*Info, error) {
	var (
		iface *net.Interface
		addr  netip.Addr
		err   error
	)
	if ifaceName == "" {
		addr, err = defaultSourceAddr()
		if err != nil {
			return nil, err
		}
		iface, err = interfaceWithAddr(addr)
		if err != nil {
			return nil, err
		}
	} else {
		iface, err = net.InterfaceByName(ifaceName)
		if err != nil {
			return nil, fmt.Errorf("network interface %q not found: %w", ifaceName, err)
		}
	}

	prefix, err := ipv4Prefix(iface, addr)
	if err != nil {
		return nil, err
	}
	info := &Info{
		Interface: iface.Name,
		Index:     iface.Index,
		MAC:       iface.HardwareAddr,
		Addr:      prefix.Addr(),
		Prefix:    prefix.Masked(),
	}
	if err := checkLocal(info); err != nil {
		return nil, err
	}
	if gw, err := defaultGateway(iface); err == nil && info.Prefix.Contains(gw) {
		info.Gateway = gw
	}
	return info, nil
}

// checkLocal rejects interfaces that are not ordinary local networks.
func checkLocal(info *Info) error {
	if len(info.MAC) != 6 {
		return fmt.Errorf("interface %q has no hardware address, so it looks like a VPN or tunnel; "+
			"CamSweep only scans the local network. Turn off the VPN or pick your Wi-Fi or Ethernet "+
			"adapter with --iface: %w", info.Interface, ErrNotLocal)
	}
	if info.Prefix.Bits() > 30 {
		return fmt.Errorf("interface %q has a /%d address with no neighbours to scan; "+
			"pick your Wi-Fi or Ethernet adapter with --iface: %w", info.Interface, info.Prefix.Bits(), ErrNotLocal)
	}
	return nil
}

func defaultSourceAddr() (netip.Addr, error) {
	conn, err := net.Dial("udp4", probeAddr)
	if err != nil {
		return netip.Addr{}, fmt.Errorf("no active network connection found (are you connected to Wi-Fi?): %w", err)
	}
	defer conn.Close()
	ua, ok := conn.LocalAddr().(*net.UDPAddr)
	if !ok {
		return netip.Addr{}, errors.New("could not determine this computer's IP address")
	}
	addr, ok := netip.AddrFromSlice(ua.IP)
	if !ok {
		return netip.Addr{}, errors.New("could not determine this computer's IP address")
	}
	return addr.Unmap(), nil
}

func interfaceWithAddr(addr netip.Addr) (*net.Interface, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("listing network interfaces: %w", err)
	}
	for i := range ifaces {
		addrs, err := ifaces[i].Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			if p, ok := toPrefix(a); ok && p.Addr() == addr {
				return &ifaces[i], nil
			}
		}
	}
	return nil, fmt.Errorf("no network interface has address %s", addr)
}

// ipv4Prefix returns the interface's IPv4 address and prefix length. If want is
// valid, that address is chosen; otherwise the first IPv4 address.
func ipv4Prefix(iface *net.Interface, want netip.Addr) (netip.Prefix, error) {
	addrs, err := iface.Addrs()
	if err != nil {
		return netip.Prefix{}, fmt.Errorf("reading addresses of %q: %w", iface.Name, err)
	}
	for _, a := range addrs {
		p, ok := toPrefix(a)
		if !ok || !p.Addr().Is4() {
			continue
		}
		if !want.IsValid() || p.Addr() == want {
			return p, nil
		}
	}
	return netip.Prefix{}, fmt.Errorf("interface %q has no IPv4 address (is it connected?)", iface.Name)
}

func toPrefix(a net.Addr) (netip.Prefix, bool) {
	ipn, ok := a.(*net.IPNet)
	if !ok {
		return netip.Prefix{}, false
	}
	addr, ok := netip.AddrFromSlice(ipn.IP)
	if !ok {
		return netip.Prefix{}, false
	}
	addr = addr.Unmap()
	ones, _ := ipn.Mask.Size()
	if addr.Is4() && ones > 32 {
		ones -= 96
	}
	p := netip.PrefixFrom(addr, ones)
	return p, p.IsValid()
}
