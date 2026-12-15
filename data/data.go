// Package data holds the reference files embedded into the CamSweep binary.
// Nothing here is fetched at runtime; oui.csv is refreshed manually with
// scripts/update-oui.go.
package data

import "embed"

// FS contains the CSV and YAML reference files listed in README.md.
//
//go:embed oui.csv camera_vendors.yaml camera_ssid_patterns.yaml ports.yaml
var FS embed.FS
