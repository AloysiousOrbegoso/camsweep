package wifi

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	wlanapi            = windows.NewLazySystemDLL("wlanapi.dll")
	procOpenHandle     = wlanapi.NewProc("WlanOpenHandle")
	procCloseHandle    = wlanapi.NewProc("WlanCloseHandle")
	procEnumInterfaces = wlanapi.NewProc("WlanEnumInterfaces")
	procScan           = wlanapi.NewProc("WlanScan")
	procBssList        = wlanapi.NewProc("WlanGetNetworkBssList")
	procQueryInterface = wlanapi.NewProc("WlanQueryInterface")
	procFreeMemory     = wlanapi.NewProc("WlanFreeMemory")
)

const (
	opcodeRadioState        = 4
	opcodeCurrentConnection = 7
	bssTypeAny              = 3

	// Windows requires drivers to finish a scan within four seconds.
	scanWait = 4 * time.Second
)

// interfaceInfo mirrors WLAN_INTERFACE_INFO.
type interfaceInfo struct {
	guid        windows.GUID
	description [256]uint16
	state       uint32
}

func scanOS(ctx context.Context) (Raw, error) {
	nets, err := scanNative(ctx)
	if err == nil {
		return Raw{Networks: nets}, nil
	}
	if ctx.Err() != nil || errors.Is(err, ErrNoAdapter) || errors.Is(err, ErrRadioOff) || errors.Is(err, ErrPermission) {
		return Raw{}, err
	}
	nets, fallbackErr := scanNetsh(ctx)
	if fallbackErr != nil {
		return Raw{}, fmt.Errorf("%w; netsh fallback: %w", err, fallbackErr)
	}
	return Raw{Networks: nets}, nil
}

// call runs a wlanapi function, which returns a Windows error code. The
// directive keeps pointers passed as uintptr alive and in place during the call.
//
//go:uintptrescapes
func call(p *windows.LazyProc, args ...uintptr) error {
	if err := p.Find(); err != nil {
		return err
	}
	code, _, _ := p.Call(args...)
	if code == 0 {
		return nil
	}
	return wlanError(p.Name, syscall.Errno(code))
}

func wlanError(name string, code syscall.Errno) error {
	// TODO(verify on windows): confirmed from Microsoft's documentation, not
	// observed with location access turned off.
	if code == windows.ERROR_ACCESS_DENIED {
		return ErrPermission
	}
	return fmt.Errorf("%s: %w", name, code)
}

func scanNative(ctx context.Context) ([]Network, error) {
	var version uint32
	var h windows.Handle
	if err := call(procOpenHandle, 2, 0, uintptr(unsafe.Pointer(&version)), uintptr(unsafe.Pointer(&h))); err != nil {
		// The WLAN service is absent on machines that have never had Wi-Fi.
		if errors.Is(err, windows.ERROR_SERVICE_NOT_ACTIVE) {
			return nil, ErrNoAdapter
		}
		return nil, err
	}
	defer call(procCloseHandle, uintptr(h), 0)

	ifaces, err := interfaces(h)
	if err != nil {
		return nil, err
	}
	on := ifaces[:0]
	for _, guid := range ifaces {
		if !radioIsOff(h, &guid) {
			on = append(on, guid)
		}
	}
	if len(on) == 0 {
		return nil, ErrRadioOff
	}
	for _, guid := range on {
		if err := call(procScan, uintptr(h), uintptr(unsafe.Pointer(&guid)), 0, 0, 0); errors.Is(err, ErrPermission) {
			return nil, err
		}
		// Any other failure leaves the system's recent list, which is still
		// worth reading.
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(scanWait):
	}

	var nets []Network
	for _, guid := range on {
		var list *byte
		if err := call(procBssList, uintptr(h), uintptr(unsafe.Pointer(&guid)), 0, bssTypeAny, 0, 0, uintptr(unsafe.Pointer(&list))); err != nil {
			return nil, err
		}
		size := *(*uint32)(unsafe.Pointer(list))
		found, err := decodeBSSList(unsafe.Slice(list, size))
		call(procFreeMemory, uintptr(unsafe.Pointer(list)))
		if err != nil {
			return nil, err
		}
		if current := currentBSSID(h, &guid); current != "" {
			for i := range found {
				found[i].Connected = found[i].BSSID == current
			}
		}
		nets = append(nets, found...)
	}
	return nets, nil
}

func interfaces(h windows.Handle) ([]windows.GUID, error) {
	// WLAN_INTERFACE_INFO_LIST: a count, an index, then the entries.
	var list *struct {
		count, index uint32
		first        interfaceInfo
	}
	if err := call(procEnumInterfaces, uintptr(h), 0, uintptr(unsafe.Pointer(&list))); err != nil {
		return nil, err
	}
	defer call(procFreeMemory, uintptr(unsafe.Pointer(list)))
	if list.count == 0 {
		return nil, ErrNoAdapter
	}
	var out []windows.GUID
	for _, info := range unsafe.Slice(&list.first, list.count) {
		out = append(out, info.guid)
	}
	return out, nil
}

// query returns a copy of the data for one WlanQueryInterface opcode.
func query(h windows.Handle, guid *windows.GUID, opcode uintptr) ([]byte, error) {
	var size uint32
	var data *byte
	if err := call(procQueryInterface, uintptr(h), uintptr(unsafe.Pointer(guid)), opcode, 0,
		uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&data)), 0); err != nil {
		return nil, err
	}
	defer call(procFreeMemory, uintptr(unsafe.Pointer(data)))
	return slices.Clone(unsafe.Slice(data, size)), nil
}

func radioIsOff(h windows.Handle, guid *windows.GUID) bool {
	b, err := query(h, guid, opcodeRadioState)
	return err == nil && allRadiosOff(b)
}

// currentBSSID returns the access point in use, or "" when not connected.
func currentBSSID(h windows.Handle, guid *windows.GUID) string {
	b, err := query(h, guid, opcodeCurrentConnection)
	if err != nil {
		return ""
	}
	return connectionBSSID(b)
}

func scanNetsh(ctx context.Context) ([]Network, error) {
	out, err := netsh(ctx, "networks", "mode=bssid")
	if err != nil {
		return nil, err
	}
	nets := parseNetsh(out)
	if len(nets) == 0 {
		return nil, errors.New("netsh listed no networks")
	}
	if out, err = netsh(ctx, "interfaces"); err == nil {
		current := parseNetshInterfaces(out)
		for i := range nets {
			nets[i].Connected = slices.Contains(current, nets[i].BSSID)
		}
	}
	return nets, nil
}

func netsh(ctx context.Context, what ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "netsh", append([]string{"wlan", "show"}, what...)...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	b, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("netsh: %w", err)
	}
	return string(b), nil
}
