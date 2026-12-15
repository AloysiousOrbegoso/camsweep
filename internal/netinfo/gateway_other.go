//go:build !linux && !darwin && !windows

package netinfo

import (
	"errors"
	"net"
	"net/netip"
)

func defaultGateway(*net.Interface) (netip.Addr, error) {
	return netip.Addr{}, errors.New("finding the gateway is not supported on this OS")
}
