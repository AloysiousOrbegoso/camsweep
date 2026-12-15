# Scoring validation

A smoke test of the scoring rules in `internal/score` against 29 modeled devices.

## Method

- Each device is a JSON fixture in `testdata/devices/`. It holds the `Input` the scorer receives
  (vendor, open ports, HTTP/RTSP banners, UPnP, mDNS, ONVIF, gateway flag), an `expect` band and a
  `basis` note saying which public information it models.
- Vendor names are only names that appear in `data/camera_vendors.yaml` (which is checked against the
  IEEE registry). No OUI prefixes are used. Vendors absent from the registry (XiongMai, Foscam) have an
  empty vendor, as the real pipeline would produce.
- Expected bands were written from what the device is (camera or not, and how much a passive scan could
  see), before running the scorer. They were not adjusted to match the output.
- `TestGoldenDevices` fails if a band differs from `expect`. Fixtures with a `known_gap` note are
  misclassified by the current rules: the mismatch is logged, and the test fails if one starts matching
  so the note is removed. `TestBandPrecisionRecall` logs the per-device and per-band table
  (`go test ./internal/score -run Precision -v`).

## Results

| Device | Score | Band | Expected | Correct |
|---|---|---|---|---|
| Hikvision IP camera | 100 | Likely camera | Likely camera | yes |
| Dahua IP camera | 100 | Likely camera | Likely camera | yes |
| Amcrest camera | 100 | Likely camera | Likely camera | yes |
| Reolink camera | 100 | Likely camera | Likely camera | yes |
| NVR | 100 | Likely camera | Likely camera | yes |
| Video doorbell (RTSP/ONVIF) | 100 | Likely camera | Likely camera | yes |
| Wyze Cam (RTSP firmware) | 85 | Likely camera | Likely camera | yes |
| Foscam camera | 80 | Likely camera | Likely camera | yes |
| XMEye/XiongMai DVR | 35 | Worth checking | Likely camera | NO |
| Ring doorbell (cloud only) | 40 | Worth checking | Worth checking | yes |
| Wyze Cam (stock firmware) | 40 | Worth checking | Worth checking | yes |
| Tuya cloud camera | 25 | Worth checking | Worth checking | yes |
| V380 camera (no open ports) | 15 | Unlikely | Worth checking | NO |
| Tuya smart plug | 25 | Worth checking | Unlikely | NO |
| ESP32 board | 15 | Unlikely | Unlikely | yes |
| Smart bulb (Realtek) | 15 | Unlikely | Unlikely | yes |
| Smart TV, printer, Chromecast, Sonos, Echo, NAS, game console, Ubiquiti AP, Windows desktop | 0 | Unlikely | Unlikely | yes |
| Home router, hotel gateway with "camera" in its page | 0 | Unlikely | Unlikely | yes |
| Phone and laptop (randomized MAC) | 0 | Unlikely | Unlikely | yes |

Per band (the three misses count against the band predicted and the band expected):

| Band | Precision | Recall |
|---|---|---|
| Unlikely | 0.94 (15/16) | 0.94 (15/16) |
| Worth checking | 0.60 (3/5) | 0.75 (3/4) |
| Likely camera | 1.00 (8/8) | 0.89 (8/9) |

26 of 29 match.

## Misclassified fixtures

1. **Tuya smart plug scores 25 (Worth checking).** The Tuya OUI plus port 6668 is exactly what a Tuya
   camera shows, so the rules cannot tell plug from camera. This is the expected cost of the
   "worth checking" band, but it means every Tuya device on a network will be flagged.
2. **V380 camera scores 15 (Unlikely).** A cloud-only camera on a generic chip with nothing listening
   shows only a medium-vendor OUI, below the 25-point floor. Passive scanning has little to see here.
3. **XMEye/XiongMai DVR scores 35, not 60.** Port 34567 alone is worth 35. The web title
   "NETSurveillance WEB" is a well-known XMEye signature but is not in the keyword list, and XiongMai
   has no IEEE registry entry. Adding that title as a keyword would lift it to Likely.

No rules were changed as part of this validation.

## Limits

- These are **modeled devices written from public documentation**, not field captures. Real firmware
  versions, settings and networks differ, and the fixtures encode my reading of that documentation.
- The set is small (29), hand-picked, and the expectations were written by the same person who knows the
  rules. This is a **smoke test**, not statistical validation. The precision and recall figures describe
  these fixtures only and say nothing about accuracy on real networks.
- Fixtures assume the discovery layer saw everything the device offers. Client isolation, firewalls,
  and timeouts reduce what the scorer receives.
- Cloud-only cameras with no local services are largely invisible to a passive scan; the band can only
  nudge, which is why results are phrased as "nothing found on the parts of the network we could see".
