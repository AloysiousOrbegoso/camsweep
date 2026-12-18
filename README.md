# CamSweep

[![CI](https://img.shields.io/github/actions/workflow/status/AloysiousOrbegoso/camsweep/ci.yml?branch=main&label=CI)](https://github.com/AloysiousOrbegoso/camsweep/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/AloysiousOrbegoso/camsweep)](https://goreportcard.com/report/github.com/AloysiousOrbegoso/camsweep)
[![Go version](https://img.shields.io/github/go-mod/go-version/AloysiousOrbegoso/camsweep)](go.mod)
[![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue.svg)](LICENSE)
[![Latest release](https://img.shields.io/github/v/release/AloysiousOrbegoso/camsweep?include_prereleases&sort=semver)](https://github.com/AloysiousOrbegoso/camsweep/releases)

**Check the Wi-Fi you are staying on for devices that look like hidden cameras, without logging
in to anything or sending anything off your computer.**

A free, open-source desktop app that helps travellers (rental, Airbnb and hotel guests) look for
hidden cameras on the Wi-Fi network they are connected to, and flags suspicious nearby Wi-Fi
networks. It is built for Windows, macOS and Linux; see [what has been tested](#tested-on).

**[Download for Windows (.exe)](https://github.com/AloysiousOrbegoso/camsweep/releases/download/v0.1.0-rc.3/camsweep-desktop_0.1.0-rc.3_windows_amd64.zip)**
· [all downloads and other systems](https://github.com/AloysiousOrbegoso/camsweep/releases)

Unzip it and run `camsweep-app.exe`. The build is not code-signed, so Windows SmartScreen will warn
you: see [Download](#download). This is a pre-release.

> **Status: pre-release.** The desktop app and the command line list the devices on your network
> and score how much each one looks like a camera, with the reasons. The scoring rules are
> transparent (every point is listed in the report and in [HOW_IT_WORKS.md](docs/HOW_IT_WORKS.md)),
> but they have **not yet been validated on real cameras**: they are checked only against modeled
> devices and a virtual network ([docs/VALIDATION.md](docs/VALIDATION.md)). It can miss a camera or
> flag something harmless. On macOS and Linux the Wi-Fi scanners and the desktop app are only
> compiled in CI; they have been run on Windows only (see [Tested on](#tested-on)).

## Contents

- [Screenshots](#screenshots)
- [Download](#download)
- [Verifying your download](#verifying-your-download)
- [Quick start](#quick-start)
- [What it does, and what it won't do](#what-it-does-and-what-it-wont-do)
- [What it can and can't detect](#what-it-can-and-cant-detect)
- [How it works](#how-it-works)
- [Usage](#usage)
- [Privacy](#privacy)
- [FAQ](#faq)
- [Progress](#progress)
- [Building from source](#building-from-source)
- [Contributing](#contributing)
- [Security](#security)
- [Licence](#licence)

## Screenshots

Both show built-in example data, not a real scan.

| Home | Results |
|---|---|
| ![CamSweep home screen with a Scan this network button](docs/images/home.png) | ![Results: one device marked Likely camera and one Worth checking, each with reasons](docs/images/results.png) |

## Download

Downloads are on the [releases page](https://github.com/AloysiousOrbegoso/camsweep/releases). Every
release so far is marked **Pre-release**, because the scoring has not been validated on real
cameras. Open the newest one and look under **Assets**. If you want a stable version, there is none
yet; you can also [build from source](#quick-start).

| You want | File |
|---|---|
| Desktop app, Windows | `camsweep-desktop_<version>_windows_amd64.zip` |
| Desktop app, macOS (Intel and Apple silicon) | `camsweep-desktop_<version>_macos_universal.zip` |
| Desktop app, Linux | `camsweep-desktop_<version>_linux_amd64.tar.gz` |
| Command line | `camsweep_<version>_<system>_<processor>` (`.zip` for Windows, `.tar.gz` otherwise) |

In the command-line names, macOS is `darwin`. Please also read [Tested on](#tested-on): the macOS
and Linux builds have not been run on real hardware.

**The builds are not code-signed.** Code signing is planned but not done yet, so Windows and macOS
will warn you. Check the file first ([Verifying your download](#verifying-your-download)), then:

**Windows** may show "Windows protected your PC" (SmartScreen). If the checksum matches, choose
**More info**, then **Run anyway**. The desktop app needs the WebView2 runtime, which Windows 11
includes.

**macOS** blocks the app the first time. Try to open it, then go to **System Settings > Privacy &
Security**, scroll down and click **Open Anyway**
([Apple's instructions](https://support.apple.com/en-us/102445)). For the command line, you can
instead remove the download mark:

```
xattr -d com.apple.quarantine ./camsweep
```

**Linux** needs WebKitGTK 4.1 for the desktop app (`libwebkit2gtk-4.1-0` on Ubuntu). It is built on
a current Ubuntu, so it may not run on older distributions.

## Verifying your download

Because the builds are unsigned, check that your file is the one the project published.

**1. Compare the checksum.** Each release has a `checksums.txt` (command line) and a
`checksums-app.txt` (desktop app). Compute your file's SHA-256 and compare it with the matching line:

```
Get-FileHash -Algorithm SHA256 <file>
shasum -a 256 <file>
sha256sum <file>
```

The first is for Windows PowerShell, the second for macOS and the third for Linux.

**2. Check the build attestation (optional, stronger).** From **v0.1.0-rc.2** on, release files
carry a signed build attestation from GitHub Actions, which ties the file to this repository's
release workflow. With the [GitHub CLI](https://cli.github.com/) installed:

```
gh attestation verify <file> --repo AloysiousOrbegoso/camsweep
```

A successful check means the file was built by this repository's workflow. It does not mean the
code is free of bugs, and it does not replace reading the source if you need that assurance.
Earlier pre-releases (such as v0.1.0-rc.1) have no attestation; use the checksum for those.

## Quick start

If you have Go installed (see [`go.mod`](go.mod) for the version), you can build and run CamSweep
from source:

```
go install github.com/AloysiousOrbegoso/camsweep/cmd/camsweep@latest
camsweep scan
```

`go install` puts the program in Go's `bin` folder (usually `~/go/bin`, or `%USERPROFILE%\go\bin`
on Windows). If your shell can't find `camsweep`, add that folder to your `PATH`.

That gives you the command line. To build the desktop app, see
[Building from source](#building-from-source).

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

## What it can and can't detect

CamSweep can only see what the network lets your computer see. Please read this before you trust
a result either way.

**It can find:**

- devices on the same Wi-Fi or wired network as you, on the same local subnet, that the network
  lets your computer reach

**It can't find:**

- cameras on a different network, for example a separate Wi-Fi network the host uses for their own
  devices, even if it is in the same building
- cameras that use a mobile (cellular) connection instead of Wi-Fi
- cameras that only record to an SD card or internal storage and are not connected to any network
- devices hidden by *client isolation*, a setting common on hotel and guest networks that stops
  devices on the same Wi-Fi from seeing each other
- devices that are switched off, asleep or out of range while you scan

More detail: [limitations](docs/LIMITATIONS.md) and the
[physical checklist](docs/PHYSICAL_CHECKLIST.md).

**A clean result is not a guarantee.** "Nothing found" means nothing was found on the parts of the
network CamSweep could see. If something worries you, check the room physically as well, and
contact the host, the platform you booked through, or the local police.

## How it works

The full description, including the score table, is in [HOW_IT_WORKS.md](docs/HOW_IT_WORKS.md).

```mermaid
flowchart LR
    A["Find your network"] --> B["Sweep the subnet + read the neighbour table"]
    B --> C["Identify each device"]
    C --> D["Score it, with reasons"]
    D --> E["Report"]
```

1. **Find your network.** CamSweep works out which network interface you are using, its address
   range and its gateway. Large ranges are capped so a scan stays quick.
2. **Sweep and read the neighbour table.** It makes a short, ordinary connection attempt to each
   address in the range. This makes your computer learn which addresses are in use, which it records
   in its own neighbour (ARP) table. CamSweep then reads that table to list the devices and their
   hardware (MAC) addresses.
3. **Identify.** It looks up the maker from the hardware address, asks devices to describe
   themselves (mDNS, SSDP, WS-Discovery, NetBIOS), and checks a short list of ports. On open web
   ports it loads the front page once, and on video-stream ports it sends only an RTSP `OPTIONS`
   request. No logins and no video.
4. **Score.** Each device except your own computer gets a score from 0 to 100, made of fixed
   points that are all listed in the report. Camera signs add points (announcing itself as an ONVIF
   video device, answering on a video-stream port, camera wording in its own descriptions, a maker or
   port associated with cameras). Signs of another kind of device take points away (it is your router,
   a printer, TV or speaker, or it uses a private address as phones do). The score puts it in one of
   three bands: **Unlikely** (0 to 24), **Worth checking** (25 to 59) or **Likely camera** (60 to 100).
5. **Report.** Show the results on screen, as text or as JSON, highest score first. If nothing but your router and
   your own computer showed up, the report warns that the network is probably hiding devices from
   each other, so the result means very little.

## Tested on

| | Windows | Linux | macOS |
|---|---|---|---|
| Network scan (`camsweep scan`) | Tested (wired Ethernet) | Tested in a virtual machine | Untested |
| Nearby Wi-Fi (`camsweep wifi`) | Tested | Parser tests only | Untested |
| Desktop app | Tested | Untested | Untested |

- **Linux** was run in WSL2 (Ubuntu 24.04) against a virtual network of fake devices: the unit tests,
  a full scan and the command line all passed. A virtual machine has no Wi-Fi radio, so the Wi-Fi
  scan was not run. Details are in [docs/TESTING.md](docs/TESTING.md).
- **macOS** has not been run at all. It is built and its tests run in CI, and will be checked in a
  later build. Treat macOS builds as experimental.
- Scores come from rules checked against modeled devices ([docs/VALIDATION.md](docs/VALIDATION.md)).
  Nothing here is a guarantee that a given camera will be found.

## Usage

### Desktop app

- **Scan this network** finds and scores the devices, then lists nearby Wi-Fi networks. You can
  cancel it.
- **Scan nearby Wi-Fi** does only the Wi-Fi part.
- The results show each score with its reasons, and say so when the network seems to be hiding
  devices.
- **What to do next** covers checking the room by hand, covering or unplugging a device,
  documenting it and who to contact.
- You can save a report as a web page, text or JSON. A report contains network names and hardware
  addresses, so share it with care.

### Command line

```
camsweep scan [--iface en0] [--cidr 192.168.1.0/24] [--timeout 60s] [--json] [--verbose] [--reverse-dns]
camsweep wifi [--json]
camsweep version
```

`camsweep wifi` lists the Wi-Fi networks your computer can hear and never joins any of them. It
flags names used by cameras and smart devices (often while they wait to be set up), radios made by
camera makers, very strong open or hidden networks, and strong extra networks from your own router.
A flag is a hint about where to look, not proof: the network may belong to a neighbor.

- **Windows:** if the system refuses, turn on location access (Settings > Privacy & security >
  Location).
- **macOS:** network names and hardware addresses are hidden without Location Services permission,
  so fewer checks can run. The command says when that happens. Building the scanner needs cgo.
- **Linux:** needs NetworkManager (`nmcli`), or `iw` and root.

The Wi-Fi scan has only been run on Windows; on Linux and macOS it is covered by parser tests only. See [Tested on](#tested-on).

`--reverse-dns` asks your router for device names. It is off by default: CamSweep only asks the
router, but the router may pass the question, which contains a local address, to a server outside
your network.

## Privacy

- **Nothing is uploaded.** CamSweep does not send scan results anywhere. The hardware-maker
  lookup uses a copy of the public IEEE registry built into the app, not an online service.
- **No telemetry.** No analytics, no crash reporting, no "phone home" and no update checks.
- **No accounts.** You don't sign up for anything.
- **Results stay with you.** CamSweep shows results on your screen. It writes them to a file only
  when you save a report in the app, or redirect the command's output yourself.
- **The window on Windows.** The desktop app draws its screens with Microsoft Edge WebView2, a part
  of Windows. CamSweep loads only its own built-in files into it. WebView2 is Microsoft's software
  and follows your Windows privacy settings.

The only network traffic a network scan makes is on the local network you are connected to, to find
the devices on it. A Wi-Fi scan asks your computer to scan for networks, as it does when you open
the list of Wi-Fi networks; it does not connect to any of them. The one exception you can switch on yourself is `--reverse-dns` (see
[Usage](#usage)).

## FAQ

**Is it legal to run this?**
CamSweep only looks at devices on a network you have already joined, in the same way your computer
discovers printers and speakers. It never logs in to devices, views video or attacks anything. Laws
differ between countries, so if you are unsure, check the rules where you are.

**CamSweep found nothing. Does that mean the room is safe?**
No. It means nothing was found on the parts of the network CamSweep could see. A camera could be on
another network, use a mobile connection, record to an SD card only, or be hidden by the network's
settings. See [What it can and can't detect](#what-it-can-and-cant-detect).

**CamSweep flagged a device. Is it definitely a camera?**
No. A flag means the device has features that cameras often have. Smart TVs, doorbells, baby
monitors and smart speakers can look similar. Read the reasons CamSweep gives, check the room, and
contact the host or the booking platform if you are still worried.

**Does it need administrator or root rights?**
Not for a network scan today. It uses ordinary network connections and reads the neighbour table
your computer already keeps.

**Will the host or other guests know I ran a scan?**
Possibly. The scan sends a small amount of ordinary traffic to every address on the local network,
and a network monitoring tool could notice that. It does not log in to or change anything.

## Progress

- [x] Phase 0: scaffold (module, layout, CLI skeleton, CI, licence)
- [x] Phase 1: discovery (network info, sweep, ARP tables, `camsweep scan` lists hosts)
- [x] Phase 2: identification (vendor lookup, mDNS/SSDP/WS-Discovery, port probes, banners)
- [x] Phase 3: scoring and report (rules, bands, reasons, coverage check, JSON/text output)
- [x] Phase 4: nearby Wi-Fi (`camsweep wifi`; macOS and Linux not yet run on hardware)
- [x] Phase 5: desktop app (Wails; run on Windows only)
- [ ] Phase 6: release (GoReleaser, builds and docs are in place; pre-releases only; first stable `v0.1.0` not tagged yet)

## Building from source

The command line needs only Go (see `go.mod` for the version):

```
go build ./cmd/camsweep
go test ./...
```

The desktop app lives in `app/` and also needs Node.js 24 and the Wails command:

```
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.2
cd app
wails build
```

The program is written to `app/build/bin/`.

- **Windows:** needs the WebView2 runtime, which Windows 11 includes.
- **Linux:** install the GTK 3 and WebKitGTK 4.1 development packages (`libgtk-3-dev` and
  `libwebkit2gtk-4.1-dev` on Ubuntu), and run `wails build -tags webkit2_41`.
- **macOS:** set `CGO_LDFLAGS="-framework UniformTypeIdentifiers"` before building.

The Linux and macOS steps follow what CI uses; the desktop app has not been run on either.

## Contributing

Bug reports, device reports and pull requests are welcome. Please read
[CONTRIBUTING.md](CONTRIBUTING.md) first. It covers the development setup, the checks to run and
the project's hard limits. Everyone taking part is expected to follow the
[Code of Conduct](CODE_OF_CONDUCT.md). For help using CamSweep, see [SUPPORT.md](SUPPORT.md).

## Security

Please don't report security problems in public issues. See [SECURITY.md](SECURITY.md) for how to
report them privately.

## Licence

MIT. See [LICENSE](LICENSE).
