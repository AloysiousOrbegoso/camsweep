# data

Reference files embedded into the binary with `go:embed` (see `data.go`). Nothing is
downloaded while CamSweep runs.

- `oui.csv`: hardware-address prefixes from the IEEE registries (MA-L, MA-M, MA-S and IAB),
  as `prefix,organization`. Registrant street addresses are left out. Refresh it manually:
  `go run ./scripts/update-oui`
- `camera_vendors.yaml`: organization names that suggest a camera, with a category. Every
  entry must match an organization in `oui.csv` (a test checks this).
- `ports.yaml`: ports checked on each device, and what CamSweep does when one is open.
- `camera_ssid_patterns.yaml` (Phase 4): conservative Wi-Fi name patterns, each with its source.
