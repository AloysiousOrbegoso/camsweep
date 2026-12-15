package score

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fixture is one modeled device in testdata/devices. Fixtures are built from
// public vendor documentation, not captured from real hardware.
type fixture struct {
	ID     string `json:"id"`
	Expect string `json:"expect"`
	Basis  string `json:"basis"`
	// KnownGap marks a fixture the current rules misclassify. The mismatch is
	// logged, not failed, and the test fails if it ever starts matching so the
	// list stays honest.
	KnownGap string `json:"known_gap,omitempty"`
	Input    Input  `json:"input"`
}

func loadFixtures(t *testing.T) []fixture {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("..", "..", "testdata", "devices", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no device fixtures found: %v", err)
	}
	var out []fixture
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var fx fixture
		if err := json.Unmarshal(b, &fx); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		switch fx.Expect {
		case BandUnlikely, BandWorth, BandLikely:
		default:
			t.Fatalf("%s: bad expect %q", f, fx.Expect)
		}
		if fx.Basis == "" {
			t.Fatalf("%s: missing basis", f)
		}
		out = append(out, fx)
	}
	return out
}

// TestGoldenDevices fails when any modeled device lands in a band other than
// the one written in its fixture.
func TestGoldenDevices(t *testing.T) {
	for _, fx := range loadFixtures(t) {
		t.Run(fx.ID, func(t *testing.T) {
			v := Evaluate(fx.Input)
			if fx.KnownGap != "" {
				if v.Band == fx.Expect {
					t.Errorf("now matches expected band %q: remove known_gap (%s)", fx.Expect, fx.KnownGap)
				} else {
					t.Logf("known gap: score %d band %q, expected %q: %s", v.Score, v.Band, fx.Expect, fx.KnownGap)
				}
				return
			}
			if v.Band != fx.Expect {
				t.Errorf("score %d band %q, expected %q (basis: %s)", v.Score, v.Band, fx.Expect, fx.Basis)
				for _, r := range v.Reasons {
					t.Logf("  %+d %s", r.Points, r.Text)
				}
			}
		})
	}
}

// TestBandPrecisionRecall logs a per-band precision/recall table and the
// per-device results. It never fails; TestGoldenDevices does that. Run with
// -v to see it.
func TestBandPrecisionRecall(t *testing.T) {
	bands := []string{BandUnlikely, BandWorth, BandLikely}
	tp, predicted, actual := map[string]int{}, map[string]int{}, map[string]int{}
	var rows strings.Builder
	for _, fx := range loadFixtures(t) {
		v := Evaluate(fx.Input)
		predicted[v.Band]++
		actual[fx.Expect]++
		ok := "yes"
		if v.Band == fx.Expect {
			tp[v.Band]++
		} else {
			ok = "NO"
		}
		fmt.Fprintf(&rows, "%-36s %3d  %-15s expected %-15s correct=%s\n", fx.ID, v.Score, v.Band, fx.Expect, ok)
	}
	t.Logf("\n%s", rows.String())
	for _, b := range bands {
		p, r := "n/a", "n/a"
		if predicted[b] > 0 {
			p = fmt.Sprintf("%.2f", float64(tp[b])/float64(predicted[b]))
		}
		if actual[b] > 0 {
			r = fmt.Sprintf("%.2f", float64(tp[b])/float64(actual[b]))
		}
		t.Logf("%-15s precision %s (%d/%d)  recall %s (%d/%d)", b, p, tp[b], predicted[b], r, tp[b], actual[b])
	}
}
