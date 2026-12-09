# CamSweep

A free, open-source desktop app that helps travellers (rental, Airbnb and hotel guests) look for
hidden cameras on the Wi-Fi network they are connected to, and flags suspicious nearby Wi-Fi
networks. It is planned for Windows, macOS and Linux.

> **Status: early development.** `camsweep scan` lists the devices on your network with their
> hardware addresses, but does not yet tell cameras apart from other devices. Do not rely on it yet.

## What it does, and what it won't do

CamSweep **helps you look. It can't guarantee anything.** Every flagged device gets a score and
the plain-language reasons behind it. When nothing is found, CamSweep says "nothing found on the
parts of the network we could see". It never says "there are no cameras here".

CamSweep identifies and fingerprints devices passively. It will **never**:

- try default or guessed passwords, or log in to any device
- open, record or display video or audio streams
- exploit vulnerabilities, deauthenticate, jam or attack any device
- connect to Wi-Fi networks you haven't joined
- send any data off your machine (no telemetry, no cloud lookups, no analytics)

Scanning is limited to the local subnet of the network you are connected to.

## Usage

```
camsweep scan [--iface en0] [--cidr 192.168.1.0/24] [--timeout 60s] [--json] [--verbose]
camsweep wifi [--json]
camsweep version
```

## Progress

- [x] Phase 0: scaffold (module, layout, CLI skeleton, CI, licence)
- [x] Phase 1: discovery (network info, sweep, ARP tables, `camsweep scan` lists hosts)
- [ ] Phase 2: identification (vendor lookup, mDNS/SSDP/WS-Discovery, port probes, banners)
- [ ] Phase 3: scoring and report (rules, bands, reasons, coverage check, JSON/text output)
- [ ] Phase 4: nearby Wi-Fi (`camsweep wifi`)
- [ ] Phase 5: desktop GUI (Wails)
- [ ] Phase 6: release (GoReleaser, builds, docs, `v0.1.0`)

## Building from source

Requires Go (see `go.mod` for the version).

```
go build ./cmd/camsweep
go test ./...
```

## Licence

MIT. See [LICENSE](LICENSE).
