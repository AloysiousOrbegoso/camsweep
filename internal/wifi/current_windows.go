package wifi

import (
	"context"
	"unsafe"

	"golang.org/x/sys/windows"
)

func currentName(context.Context) string {
	var version uint32
	var h windows.Handle
	if err := call(procOpenHandle, 2, 0, uintptr(unsafe.Pointer(&version)), uintptr(unsafe.Pointer(&h))); err != nil {
		return ""
	}
	defer call(procCloseHandle, uintptr(h), 0)
	ifaces, err := interfaces(h)
	if err != nil {
		return ""
	}
	for _, guid := range ifaces {
		if b, err := query(h, &guid, opcodeCurrentConnection); err == nil {
			if name := connectionSSID(b); name != "" {
				return name
			}
		}
	}
	return ""
}
