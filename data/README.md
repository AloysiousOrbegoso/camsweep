# data

Embedded into the binary with `go:embed` (from Phase 2 on):

- `oui.csv`: IEEE MA-L/MA-M/MA-S snapshot, refreshed by `scripts/update-oui.go`
- `camera_vendors.yaml`: vendor-name substrings mapped to a category and weight
- `camera_ssid_patterns.yaml`: conservative SSID patterns, each with its source
- `ports.yaml`: ports probed per host
