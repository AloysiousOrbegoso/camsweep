# Fake LAN rig (Linux, needs root)

Builds a small network out of Linux network namespaces so the real scan
pipeline can run against imitation devices, including real ARP, multicast
SSDP and WS-Discovery. Nothing leaves the machine.

| Namespace | Address | Role | MAC |
|---|---|---|---|
| fl-gw | 10.77.0.1 | router (also owns the bridge `br0`) | kernel-chosen |
| fl-scan | 10.77.0.10 | the scanner (interface `sc0`) | kernel-chosen |
| fl-cam | 10.77.0.20 | camera: HTTP "IP Camera", RTSP OPTIONS on 554, ONVIF, SSDP | 00:BC:99:11:22:33 (Hikvision) |
| fl-prn | 10.77.0.30 | printer: HTTP, SSDP `device:Printer:1` | 00:01:E6:44:55:66 (Hewlett Packard) |
| fl-phn | 10.77.0.40 | phone: no services | DA:A1:19:77:88:99 (randomized) |

The fake devices are `devices/` (library) and `fakedev/` (one process per namespace).

## Run it (WSL2 Ubuntu)

WSL2 needs a kernel with namespaces/veth/bridge (the default one has them).

```sh
cd /path/to/camsweep
go build -o /tmp/fakedev ./scripts/fakelan/fakedev
go test -c -tags fakelan -o /tmp/scan.test ./internal/scan
sudo FAKEDEV_BIN=/tmp/fakedev ./scripts/fakelan/setup.sh
sudo ip netns exec fl-scan /tmp/scan.test -test.run TestFakeLANRig -test.v
sudo ./scripts/fakelan/teardown.sh
```

Building before `sudo` avoids needing `go` on root's PATH. Setup logs for each
device are in `/run/fakelan/*.log`. To try the CLI by hand:
`sudo ip netns exec fl-scan ./camsweep scan --iface sc0`.

The test fails (not skips) if the rig is missing, so a green run means the rig was used.
