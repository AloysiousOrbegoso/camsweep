package arp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os/exec"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

func readTable(ctx context.Context) ([]Entry, error) {
	entries, err := readIPNetTable2()
	if err == nil {
		return entries, nil
	}
	cmd := exec.CommandContext(ctx, "arp", "-a")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, cmdErr := cmd.Output()
	if cmdErr != nil {
		return nil, fmt.Errorf("reading neighbor table: GetIpNetTable2: %v; arp -a: %w", err, cmdErr)
	}
	return ParseWindowsArp(bytes.NewReader(out))
}

// mibIpNetRow2 mirrors MIB_IPNET_ROW2 from netioapi.h. golang.org/x/sys/windows
// does not wrap GetIpNetTable2, so the layout is declared here.
// https://learn.microsoft.com/en-us/windows/win32/api/netioapi/ns-netioapi-mib_ipnet_row2
type mibIpNetRow2 struct {
	Address               windows.RawSockaddrInet // SOCKADDR_INET, 28 bytes
	InterfaceIndex        uint32
	InterfaceLuid         uint64
	PhysicalAddress       [32]byte // IF_MAX_PHYS_ADDRESS_LENGTH
	PhysicalAddressLength uint32
	State                 uint32 // NL_NEIGHBOR_STATE
	Flags                 uint8  // IsRouter:1, IsUnreachable:1
	_                     [3]byte
	ReachabilityTime      uint32
}

type mibIpNetTable2 struct {
	NumEntries uint32
	Table      [1]mibIpNetRow2
}

// Layout guards: the build fails if the struct does not match the C layout on
// 64-bit Windows (88-byte rows, table starting at offset 8).
var (
	_ [88 - unsafe.Sizeof(mibIpNetRow2{})]byte
	_ [unsafe.Sizeof(mibIpNetRow2{}) - 88]byte
	_ [8 - unsafe.Offsetof(mibIpNetTable2{}.Table)]byte
	_ [unsafe.Offsetof(mibIpNetTable2{}.Table) - 8]byte
	_ [72 - unsafe.Offsetof(mibIpNetRow2{}.PhysicalAddressLength)]byte
	_ [unsafe.Offsetof(mibIpNetRow2{}.PhysicalAddressLength) - 72]byte
)

// NL_NEIGHBOR_STATE values at or above NlnsProbe have a resolved address.
const nlnsProbe = 2

var procGetIpNetTable2 = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetIpNetTable2")

func readIPNetTable2() ([]Entry, error) {
	if err := procGetIpNetTable2.Find(); err != nil {
		return nil, err // Call would panic on a missing proc
	}
	var table *mibIpNetTable2
	r, _, _ := procGetIpNetTable2.Call(uintptr(windows.AF_INET), uintptr(unsafe.Pointer(&table)))
	if errors.Is(syscall.Errno(r), windows.ERROR_NOT_FOUND) {
		return nil, nil // empty table
	}
	if r != 0 {
		return nil, syscall.Errno(r)
	}
	defer windows.FreeMibTable(unsafe.Pointer(table))

	rows := unsafe.Slice(&table.Table[0], table.NumEntries)
	out := make([]Entry, 0, len(rows))
	for i := range rows {
		row := &rows[i]
		if row.Address.Family != windows.AF_INET || row.State < nlnsProbe || row.PhysicalAddressLength != 6 {
			continue
		}
		sa := (*windows.RawSockaddrInet4)(unsafe.Pointer(&row.Address))
		out = append(out, Entry{
			IP:      netip.AddrFrom4(sa.Addr),
			MAC:     net.HardwareAddr(append([]byte(nil), row.PhysicalAddress[:6]...)),
			IfIndex: int(row.InterfaceIndex),
		})
	}
	return out, nil
}
