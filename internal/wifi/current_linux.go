package wifi

import "context"

// TODO(verify on linux): the parser is tested, but this has not been run on
// real hardware.
func currentName(ctx context.Context) string {
	out, err := run(ctx, "nmcli", "-t", "-f", "ACTIVE,SSID", "device", "wifi", "list", "--rescan", "no")
	if err != nil {
		return ""
	}
	return parseActiveSSID(out)
}
