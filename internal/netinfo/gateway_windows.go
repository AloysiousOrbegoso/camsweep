package netinfo

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"unsafe"

	"golang.org/x/sys/windows"
)

// defaultGateway asks GetAdaptersAddresses for the gateways of iface.
func defaultGateway(iface *net.Interface) (netip.Addr, error) {
	size := uint32(15 * 1024)
	for range 4 {
		buf := make([]byte, size)
		first := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0]))
		err := windows.GetAdaptersAddresses(windows.AF_INET, windows.GAA_FLAG_INCLUDE_GATEWAYS, 0, first, &size)
		if errors.Is(err, windows.ERROR_BUFFER_OVERFLOW) {
			continue
		}
		if err != nil {
			return netip.Addr{}, fmt.Errorf("reading adapter addresses: %w", err)
		}
		for a := first; a != nil; a = a.Next {
			if int(a.IfIndex) != iface.Index && windows.UTF16PtrToString(a.FriendlyName) != iface.Name {
				continue
			}
			for g := a.FirstGatewayAddress; g != nil; g = g.Next {
				if addr, ok := netip.AddrFromSlice(g.Address.IP()); ok && addr.Unmap().Is4() {
					return addr.Unmap(), nil
				}
			}
			return netip.Addr{}, errNoGateway
		}
		return netip.Addr{}, errNoGateway
	}
	return netip.Addr{}, errors.New("reading adapter addresses: buffer kept growing")
}
