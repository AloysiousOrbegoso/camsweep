# How CamSweep works

CamSweep looks at the network you are connected to, works out what is on it, and tells you which
devices look like cameras and why. It identifies devices only. It never logs in to one and never
opens a video stream.

## The network scan

### 1. Which network

It picks the active Wi-Fi or Ethernet interface with a default route and reads its IPv4 address,
subnet and gateway. A scan covers at most a /22 (1024 addresses). On a larger network, common in
hotels, it scans the /24 around your own address plus the gateway, and says so.

### 2. Finding devices

- It tries to connect to ports 80, 443, 554, 8000 and 8080 on every address and sends one small UDP
  datagram to port 9. Even when nothing answers, this makes your operating system look up each
  address on the local network.
- It then reads the operating system's neighbor (ARP) table, which gives the hardware (MAC) address
  of everything that answered that lookup.
- It asks the network who is there with three standard discovery protocols: mDNS, SSDP (UPnP) and
  ONVIF WS-Discovery. ONVIF is the protocol many IP cameras use to announce themselves.

None of this needs administrator rights.

### 3. Asking each device what it is

| Ports | What CamSweep does |
|---|---|
| 554, 8554 (RTSP) | Sends one `OPTIONS` request and reads the server name. Never `DESCRIBE`, `SETUP` or `PLAY`. |
| 80, 81, 88, 8000, 8080, 8081 (web) | Requests the front page once. |
| 443, 8443 (secure web) | The same, and reads the certificate's names. |
| 1935, 37777, 34567, 8899, 6668, 5000, 9000, 23 | Checks whether the port is open. Sends nothing. |

The list is in [`data/ports.yaml`](../data/ports.yaml). CamSweep does not follow redirects to other
hosts, fill in forms or send any password.

It also reads device names where available. `--reverse-dns` additionally asks your router for
names; it is off by default.

### 4. Who made it

The first part of a MAC address identifies the maker. CamSweep carries a copy of the IEEE registry,
so this lookup happens on your computer. Phones and laptops often use a random "private" address,
which has no maker.

### 5. The score

Each rule that matches adds or removes points and gives a reason in plain words. The total is kept
between 0 and 100.

| Signal | Points |
|---|---|
| Answers ONVIF discovery as a video transmitter | +70 |
| Answers on the video streaming protocol (RTSP) | +45 |
| Made by a camera or video recorder maker | +40 |
| Describes itself with camera words | +35 |
| Port 37777, 34567 or 8899 open (common on cameras) | +35 |
| Made with a chip common in cheap cameras, plugs and bulbs | +15 |
| RTMP port 1935 open | +15 |
| Tuya smart-device port 6668 open | +10 |
| Uses a random private address | −20 |
| Identifies as a printer, TV, speaker, NAS, phone or computer | −30 |
| Is your router | −50 |

| Score | Label |
|---|---|
| 60 to 100 | Likely camera |
| 25 to 59 | Worth checking |
| 0 to 24 | Unlikely |

The weights have not yet been validated against real cameras. The rules are in
[`internal/score/score.go`](../internal/score/score.go).

### 6. Could it see anything?

If nothing but your router and your own computer answered, the network is probably keeping guests
apart from each other. CamSweep says so, because a clean result then means very little.

## Nearby Wi-Fi

The Wi-Fi check lists the networks in range without joining any of them. It flags:

- a network name that matches a known camera or camera-setup pattern
  ([`data/camera_ssid_patterns.yaml`](../data/camera_ssid_patterns.yaml) records where each comes from)
- an access point made by a camera maker
- an open network with a very strong signal that is not yours
- a hidden network with a very strong signal
- a second strong network that seems to come from the same router as yours

## Privacy

The only network traffic is to your local network. There is no telemetry, no account and no online
lookup. Reports are saved only when you ask for one.
