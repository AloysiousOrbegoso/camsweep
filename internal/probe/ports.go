package probe

import (
	"fmt"

	"go.yaml.in/yaml/v3"

	"github.com/AloysiousOrbegoso/camsweep/data"
)

// Protocols a port can be checked with.
const (
	ProtoTCP   = "tcp"   // connect and close only
	ProtoHTTP  = "http"  // one GET /
	ProtoHTTPS = "https" // one GET / over TLS
	ProtoRTSP  = "rtsp"  // one OPTIONS request
)

// PortSpec is one entry of data/ports.yaml.
type PortSpec struct {
	Port  int    `yaml:"port"`
	Proto string `yaml:"proto"`
	Label string `yaml:"label"`
}

// LoadPorts reads the embedded data/ports.yaml.
func LoadPorts() ([]PortSpec, error) {
	b, err := data.FS.ReadFile("ports.yaml")
	if err != nil {
		return nil, fmt.Errorf("opening embedded ports.yaml: %w", err)
	}
	return parsePorts(b)
}

func parsePorts(b []byte) ([]PortSpec, error) {
	var doc struct {
		Ports []PortSpec `yaml:"ports"`
	}
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("parsing ports.yaml: %w", err)
	}
	seen := map[int]bool{}
	for _, p := range doc.Ports {
		switch p.Proto {
		case ProtoTCP, ProtoHTTP, ProtoHTTPS, ProtoRTSP:
		default:
			return nil, fmt.Errorf("ports.yaml: port %d has unknown proto %q", p.Port, p.Proto)
		}
		if p.Port <= 0 || p.Port > 65535 || seen[p.Port] {
			return nil, fmt.Errorf("ports.yaml: bad or duplicate port %d", p.Port)
		}
		seen[p.Port] = true
	}
	return doc.Ports, nil
}
