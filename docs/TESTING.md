# Manual test plan for real hardware

The unit tests replay captured and hand-written responses. This plan checks what
they cannot: whether `camsweep scan`, `camsweep wifi` and the desktop app find
real cameras on real networks, on Windows, macOS and Linux.

Test only on networks you own or have permission to test, with your own devices.
CamSweep never logs in and never pulls video, and no test here asks you to. Set
cameras up with their own apps, then leave the scan to CamSweep.

## What has been observed so far

Each expected result below is marked:

- **Observed**: seen on 2026-12-14 with commit `1cd994f` on Windows 11, on a
  wired Ethernet connection, with no test camera present.
- **From code**: read from the source at that commit and not yet seen on real
  hardware. A difference is a finding: record it.

Nothing has been observed on macOS, on real Linux hardware, with `scan` over a
Wi-Fi connection, or on a guest or client-isolated network.

### Linux in a virtual machine (2026-12-16)

Run in WSL2 (Ubuntu 24.04.5, kernel 6.6.87.2-microsoft-standard-WSL2) as root,
against the virtual LAN in `scripts/fakelan/`: five network namespaces on a
bridge (router, scanner, a fake camera, a fake printer and a phone with a
randomized address). The binaries were cross-compiled from Windows.

- **Passed:** every package's unit tests, built for Linux and run there (arp,
  camsweep, discover, netinfo, oui, probe, report, scan, score, wifi).
- **Passed:** `TestFakeLANRig`, a full `scan.Run` over a real 10.77.0.0/24
  subnet. The camera scored 100 "Likely camera" from ONVIF WS-Discovery, RTSP
  OPTIONS, UPnP text and the Hikvision OUI. The printer, router and
  randomized-MAC phone scored 0 "Unlikely". Multicast WS-Discovery and SSDP
  both worked on the virtual bridge.
- **Passed:** `camsweep scan --iface sc0 --cidr 10.77.0.0/24` produced the same
  results through the CLI.
- **Not covered:** `camsweep wifi`. WSL has no Wi-Fi radio and no `nmcli` or
  `iw`; the CLI fails with a clear error. The `nmcli` parser is covered by unit
  tests only.
- **Not covered:** the desktop app on Linux, and real Linux hardware.

The devices in the virtual LAN are modeled on public documentation, so this
checks the pipeline, not how real cameras behave.

Scoring and the report come from
[pull request 11](https://github.com/AloysiousOrbegoso/camsweep/pull/11), which
is merged. Test a build that includes it.

## Equipment

- A computer for each operating system you test. Record its version.
- A router you control that can provide a guest network and client isolation
  (also called AP isolation).
- Cameras, ideally one of each:
  - a Tuya / Smart Life camera
  - a V380 camera
  - an XMEye / ICSee camera
  - a camera built into a USB charger
- A few ordinary devices (phone, printer, TV, smart plug) to check for false
  alarms.
- Optional: Wireshark, for the traffic check and for captures.

Before each test, confirm each camera is on the network and note its IP from the
router's client list or the camera's app. Without that, a missed camera and a
camera that is switched off look the same. Some cameras can also run as their
own Wi-Fi hotspot or record only to a memory card. Record which mode each one
is in.

## Build and record the version

Needs the Go version named in `go.mod`, or newer. From a checkout of the
repository:

Windows (PowerShell):

```powershell
go build -o camsweep.exe ./cmd/camsweep
```

macOS and Linux:

```sh
go build -o camsweep ./cmd/camsweep
```

The commands below are written as `camsweep`. Run `./camsweep` on macOS and
Linux, and `.\camsweep.exe` on Windows. No administrator or `sudo` should be
needed. If a test only works with it, record that.

`camsweep version` prints `camsweep dev` for a plain build (**observed**). Since
that does not identify the build, record the output of `git rev-parse --short
HEAD` with your results.

## 1. Smoke test on each operating system

Run these once per computer. Error messages go to stderr with exit status 1.
The Windows results were observed from Git Bash.

| Command | Expected | Source |
| --- | --- | --- |
| `camsweep version` | `camsweep dev`, exit 0 | observed |
| `camsweep scan --help` | flags `--cidr`, `--iface`, `--json`, `--reverse-dns`, `--timeout` (default `1m0s`), `--verbose`; exit 0 | observed |
| `camsweep wifi` | a list of nearby networks, exit 0; see [section 8](#8-nearby-wi-fi) | observed, commit `060fefe` |
| `camsweep scan --timeout 0` | `Error: --timeout must be positive, e.g. 60s` | observed |
| `camsweep scan --cidr nonsense` | `Error: --cidr "nonsense" is not a valid range such as 192.168.1.0/24` | observed |
| `camsweep scan --cidr 10.0.0.0/16` | `Error: --cidr 10.0.0.0/16 is too large; the largest range CamSweep scans is a /22 (1024 addresses)` | observed |
| `camsweep scan --cidr 8.8.8.0/24` | `Error: --cidr 8.8.8.0/24 is outside the network you are connected to (...); CamSweep only scans your local network` | observed |
| `camsweep scan --iface nope0` | error beginning `Error: network interface "nope0" not found` | observed (the text after it may differ by OS) |
| `camsweep scan --timeout 1s` | exit 0 and a `Note:` that the scan hit its time limit, so devices or details may be missing | observed |
| `camsweep scan` with Wi-Fi and Ethernet off | `Error: no active network connection found (are you connected to Wi-Fi?)` | from code |
| `camsweep scan --iface <VPN adapter>` | refused: not a local Wi-Fi or Ethernet network | from code |
| Ctrl+C during a scan | `Error: scan cancelled`, exit 1 | from code |

Also record:

- Whether a firewall or local network permission prompt appeared, what it said,
  and what you chose. On macOS, check this from the terminal app you normally
  use. If anything was blocked, rerun after allowing it and compare.
- Whether the right adapter was chosen (the `Network:` line). Repeat with a VPN
  connected.
- Whether the router appears, with hardware addresses filled in. A warning that
  the list of nearby devices could not be read is a bug on that OS.

## 2. What a normal report looks like

The text report has this shape (layout **observed** for a scan with nothing
camera-like; the other parts are **from code**):

```text
Network: <adapter>, this computer is <ip> (<subnet>)
Router:  <ip>
Scanned: <range> (<N> addresses) in <seconds>s

Found <N> other devices.
Nothing camera-like was found on the parts of the network we could see.
A camera can still be on another network, or record without using one.

<ip>  <hardware address>  <router, this computer, private address or vendor>
    Unlikely (score 0 of 100)
       -50  is this network's router
    Open ports:  80 (web page)
    ...
```

When something scores 25 or more, the two "Nothing camera-like" lines are
replaced by `Likely camera: N. Worth checking: M.` and a line saying a score is
a hint, not proof.

For every report, check:

- Each score equals the sum of its reason points, limited to 0 to 100.
- The band matches the score: 0 to 24 `Unlikely`, 25 to 59 `Worth checking`,
  60 to 100 `Likely camera`.
- Every reason is backed by something real. For example, "answers video
  streaming (RTSP) requests" needs an `RTSP:` line for that device.
- Devices are sorted by score. This computer comes last, with no score.
- The router is labeled `router` and loses 50 points (**observed**).
- Phones with private addresses are labeled and lose 20 points (the label and
  penalty were **observed**; check that the devices really are phones or
  laptops).

## 3. Network scenarios

Run each scenario from each operating system where you can, three times each.
Keep the camera and the computer in the positions shown.

| # | Computer | Camera | Expected (not observed) |
| --- | --- | --- | --- |
| A | home network, Wi-Fi | home network | camera listed |
| B | home network, Ethernet | home network, Wi-Fi | camera listed |
| C | guest network | home network | camera not listed; the router normally keeps the two apart |
| D | guest network | guest network | depends on the router; usually isolated, see below |
| E | network with client isolation on | same network | camera probably not listed, see below |

For C to E, the result must never read as "this place is safe". The report may
say that nothing was found on the parts of the network it could see.

When nothing but the router and this computer answers, the report must show:

```text
IMPORTANT: Nothing but the router and this computer showed up. This network is probably keeping devices hidden from each other (guest or client isolation), so this result means very little: ...
```

The notice depends on seeing no other device at all. If another device is still
visible while the camera is hidden, there will be no notice. That is how the
code works today, but record it with the router model and its settings, because
it is where a user could be misled.

If CamSweep does list a camera under C, D or E, record it: the isolation did not
block that traffic.

### Large networks (optional)

On a network larger than /22, CamSweep scans only the /24 around this computer,
plus the router, and says so in a `Note:` (**from code**). Check that `--cidr`
can select another /24 in the same network.

## 4. Camera checks

With each camera on the home network (scenario A), run:

```sh
camsweep scan --verbose
```

`--verbose` prints `Finding devices...`, then `Identifying devices...`, with
percentages (**observed**).

The table lists signals the code can score. It does **not** say what any camera
will send: that is what this test is for, so record the actual result.

| Camera | Signals to look for (from code) |
| --- | --- |
| Tuya / Smart Life | port 6668 (+10); hardware vendor Tuya, Espressif, Realtek, Ingenic, Beken or Bouffalo (+15) |
| V380 | the word `v380` in a web page, UPnP or Bonjour field (+35); RTSP on 554 or 8554 (+45); port 8899 (+35) |
| XMEye / ICSee | port 34567 (+35); port 8899 (+35, counted once with 34567); `xmeye` or `icsee` as above (+35); RTSP (+45); ONVIF (+70) |
| USB-charger camera | unknown; record everything the report shows for it |

Other rules that can apply to any device: ONVIF network video transmitter (+70),
RTSP (+45), a known camera brand's hardware address (+40), a camera-related word
such as `camera`, `ipcam`, `onvif`, `nvr` or `smart life` (+35), a hardware
address from Tuya, Espressif, Realtek, Ingenic, Beken, Bouffalo or HiSilicon
(+15), RTMP on 1935 (+15), looks like another kind of device (-30).

Note that 6668 plus a Tuya hardware address is only 25, the lowest `Worth
checking` score, and a Tuya smart plug could score the same. Scan a smart plug
too if you have one, and compare.

A camera that is on the network (confirmed from the router) but shows no useful
signal is a result, not a failed test run. Record its open ports and vendor, or
that it did not appear at all. Also record:

- Whether it was still found while idle, and while its app was showing video.
- False alarms: any ordinary device scoring 25 or more, with its reasons.

For the USB-charger camera, also look at the list of nearby Wi-Fi networks for a
new name that appears when you plug it in: run `camsweep wifi` before and after.

## 5. Timing

For a /24, the targets are a sweep under 15 seconds and a whole scan under 60
seconds. Record the time on the `Scanned: ... in X.Xs` line for each run. For
reference, one wired Windows run on a /24 took 13.1 s with three other devices
(**observed**).

The report has no separate sweep time. To approximate it, time with a stopwatch
from the start until `Identifying devices...` appears in a `--verbose` run. That
includes multicast discovery, so it is an upper bound.

## 6. Traffic check (optional)

Capture a scan in Wireshark and filter on one camera: `ip.addr == <camera ip>`.
From the code, you should see only:

- a UDP datagram to port 9
- TCP connections to the ports in [`data/ports.yaml`](../data/ports.yaml)
- one `GET /` on each open web port, with no redirect followed
- one RTSP `OPTIONS` on each open RTSP port
- a NetBIOS name query (UDP 137)
- multicast discovery (mDNS, SSDP, ONVIF WS-Discovery) and replies to it
- a `GET` of the UPnP description the device itself announced, if it did
- ordinary ARP, TCP and TLS handshake traffic from the operating system

There must be no login or password, no `Authorization` header, and no RTSP
`DESCRIBE`, `SETUP` or `PLAY`. Treat any of these as a serious bug.

## 7. Turn captures into test fixtures

Real responses are the most useful thing this testing produces. The layout is
described in [`testdata/README.md`](../testdata/README.md).

| Capture | How | Folder |
| --- | --- | --- |
| Neighbor table | `arp -a` (Windows), `arp -an` (macOS), `ip neigh` (Linux) | `testdata/arp/` |
| mDNS, SSDP, UPnP XML, ONVIF ProbeMatch | from a Wireshark capture of a scan | `testdata/discover/` |
| Web page, RTSP `OPTIONS` reply, NetBIOS reply | from the same capture | `testdata/probe/` |

Before adding a file, replace personal information: hardware addresses (keep the
first three bytes if the vendor matters to a test), IP addresses, Wi-Fi names,
hostnames, user-given device names, serial numbers, UPnP and ONVIF identifiers,
cloud device IDs, and locations. Check hex dumps too, where these are easy to
miss. Never commit the raw capture.

## 8. Nearby Wi-Fi

```sh
camsweep wifi
camsweep wifi --json
```

**Observed** on 2026-12-14 with commit `060fefe` on Windows 11, with the Wi-Fi
adapter on but not connected:

- The scan took about 4.5 s and listed the same 11 addresses as
  `netsh wlan show networks mode=bssid` run straight afterwards, on the 2.4 and
  5 GHz bands, open and WPA2-Personal.
- One open network with a weak signal was flagged by its `MV` + digits name, the
  pattern used for V380 cameras. Which device sends it was not checked.

Not yet observed on any hardware:

- macOS (with and without Location Services permission) and Linux (`nmcli`, and
  `iw` as root).
- Windows while connected to Wi-Fi: the network you are on should be marked, and
  strong extra networks from the same router flagged.
- Windows with location access turned off: expected to print an error that says
  where to turn it on (**from code**).
- The `netsh` fallback on a real machine, WPA3 networks, the 6 GHz band.
- The strong open, strong hidden, camera-maker and same-router flags.

Check each of these:

- Compare the list with the one the operating system shows. Record what is
  missing on either side.
- Set each camera to its setup mode (its own hotspot), run the scan and record
  whether it is flagged, and the exact form of its name with the digits changed.
- Note false alarms: ordinary networks that were flagged, and why.
- Confirm that the computer did not join any network.

The output contains names and addresses of your neighbors' networks. Do not
commit or post it.

## 9. Desktop app

Build it as described under [Building from source](../README.md#building-from-source).
The scan is the same code as `camsweep scan` and `camsweep wifi`, so the
camera checks above apply to it too.

**Observed** on 2026-12-14 on Windows 11, with a build of the commit that added
the app, on a home network with no test camera present:

- The window opens, and the Home, Scanning, Results and About screens appear.
- A network scan lists devices with their scores, and nearby Wi-Fi networks are
  listed on their own tab. The Cancel button is shown while it runs.

**Observed** in a browser against `wails dev` on the same computer (the same
screens and Go code, not the native window):

- Cancel stops the scan and says that nothing new was recorded.
- Rows expand to show the reasons, and tabs and rows work from the keyboard.
- The What to do next screen includes the physical checklist.
- Dark and light mode, and a window 480 by 700.

Not yet observed:

- Saving a report through the native dialog, in any of the three formats.
- Cancel pressed in the native window.
- The client isolation notice and a device scoring 25 or more.
- macOS and Linux: whether the app builds and starts, the system prompts it
  triggers, and the screens.

Check each of these:

- Compare the devices and scores with `camsweep scan` run straight afterwards.
- Save each format, open the file, and confirm it matches the screen. Cancel the
  dialog once.
- Use every screen with the keyboard only.
- Switch the system between light and dark while the app is open.
- With Wireshark, confirm that starting the app and saving a report make no
  connection from CamSweep outside the local network. Record anything WebView2
  itself sends.

## Results

`camsweep scan --json` prints the same findings as data, which is easier to
compare between runs. In Windows PowerShell 5.1, `>` writes UTF-16, so use:

```powershell
cmd /c ".\camsweep.exe scan --json > scan.json"
```

Reports contain addresses and device names. Keep them out of the repository.

Copy this table for each round:

| Date | Commit | OS | Scenario | Device | Found? | Score and band | Reasons shown | Time (s) | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
|  |  |  |  |  |  |  |  |  |  |
