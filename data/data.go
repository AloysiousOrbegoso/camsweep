// Package data holds the reference files embedded into the CamSweep binary.
// Nothing here is fetched at runtime; oui.csv is refreshed manually with
// scripts/update-oui.go.
package data

import "embed"

// FS contains oui.csv, camera_vendors.yaml and ports.yaml.
//
//go:embed oui.csv camera_vendors.yaml ports.yaml
var FS embed.FS
