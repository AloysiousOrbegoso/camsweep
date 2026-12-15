package wifi

import (
	"context"
	"fmt"
	"time"

	"github.com/AloysiousOrbegoso/camsweep/internal/oui"
)

// Result is the outcome of one look at the nearby networks.
type Result struct {
	ScannedAt time.Time `json:"scannedAt"`
	Networks  []Network `json:"networks"`
	Notices   []string  `json:"notices"`
}

const withheldNotice = "The system hid the network names and addresses, so the name, maker and " +
	"hidden-network checks could not run. Turn on location access for this app to run them. " +
	"CamSweep does not record or send your location."

// Scan lists nearby networks and applies the flag rules. It never joins any.
func Scan(ctx context.Context) (Result, error) {
	raw, err := scanOS(ctx)
	if err != nil {
		return Result{}, err
	}
	db, err := oui.Load()
	if err != nil {
		return Result{}, err
	}
	a, err := NewAnalyzer(db)
	if err != nil {
		return Result{}, fmt.Errorf("loading Wi-Fi rules: %w", err)
	}
	return result(a, raw), nil
}

func result(a *Analyzer, raw Raw) Result {
	r := Result{ScannedAt: time.Now(), Networks: []Network{}, Notices: []string{}}
	if raw.NamesWithheld {
		r.Notices = append(r.Notices, withheldNotice)
		// A withheld name is not a hidden one.
		for i := range raw.Networks {
			raw.Networks[i].Hidden = false
		}
	}
	r.Networks = append(r.Networks, a.Analyze(raw.Networks)...)
	return r
}
