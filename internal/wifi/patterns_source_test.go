package wifi

import (
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/AloysiousOrbegoso/camsweep/data"
)

// Every pattern must cite a page that was actually read and states the format.
func TestPatternSourcesVerified(t *testing.T) {
	b, err := data.FS.ReadFile("camera_ssid_patterns.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Patterns []struct {
			Label  string `yaml:"label"`
			Regex  string `yaml:"regex"`
			Source string `yaml:"source"`
		} `yaml:"patterns"`
	}
	if err := yaml.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Patterns) == 0 {
		t.Fatal("no patterns")
	}
	urlRe := regexp.MustCompile(`^verified: https://\S+`)
	for _, p := range doc.Patterns {
		if !urlRe.MatchString(p.Source) || strings.Contains(strings.ToLower(p.Source), "not verified") {
			t.Errorf("pattern %q: source %q must start with \"verified: https://...\"", p.Regex, p.Source)
		}
	}
}

func TestVerifiedPatternExamples(t *testing.T) {
	a := analyzer(t)
	// Examples taken from the cited vendor pages.
	for _, name := range []string{"GW_AP_1234567", "BLINK-0a1b", "BLINK-1234"} {
		if got := codes(a.Analyze([]Network{{SSID: name}})[0]); got != FlagName {
			t.Errorf("%q: flags %q, want %q", name, got, FlagName)
		}
	}
	for _, name := range []string{"Hikmat_Home", "Arlo's WiFi", "Wyze Guest", "CAMPUS-WIFI", "ESP_Home",
		"GW_IPC_1234", "BLINK-12345", "Blink Cafe", "GW_APARTMENT"} {
		if got := codes(a.Analyze([]Network{{SSID: name}})[0]); got != "" {
			t.Errorf("%q: flags %q, want none", name, got)
		}
	}
}
