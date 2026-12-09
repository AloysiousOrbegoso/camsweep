package oui

import (
	"net"
	"slices"
	"strings"
	"testing"
)

// Synthetic registry rows: made-up organizations, real-format prefixes.
const registry = `prefix,organization
00AA11,Example Hikvision Digital Technology Co.
00AA12,Example Espressif Inc.
00AA13,Example Engineering Spring Taxis Ltd
00AA14,Generic Networks Inc.
00AA140,Example Dahua Technology (MA-M block)
00AA1401A,Example Ring LLC (MA-S block)
`

func testDB(t *testing.T) *DB {
	t.Helper()
	db, err := ParseRegistry(strings.NewReader(registry))
	if err != nil {
		t.Fatal(err)
	}
	db.vendors, err = parseVendors([]byte(`vendors:
  - {name: Hikvision, category: strong, match: ["Hikvision"]}
  - {name: Dahua,     category: strong, match: ["Dahua"]}
  - {name: Ring,      category: strong, match: ["Ring"]}
  - {name: Axis,      category: strong, match: ["Axis"]}
  - {name: Espressif, category: medium, match: ["Espressif"]}
`))
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func mac(s string) net.HardwareAddr {
	m, err := net.ParseMAC(s)
	if err != nil {
		panic(err)
	}
	return m
}

func TestLookup(t *testing.T) {
	db := testDB(t)
	tests := []struct {
		mac      string
		org      string
		brand    string
		category string
		random   bool
	}{
		{"00:aa:11:01:02:03", "Example Hikvision Digital Technology Co.", "Hikvision", Strong, false},
		{"00:aa:12:01:02:03", "Example Espressif Inc.", "Espressif", Medium, false},
		// "Ring" and "Axis" must not match inside "Engineering", "Spring" or "Taxis".
		{"00:aa:13:01:02:03", "Example Engineering Spring Taxis Ltd", "", "", false},
		// MA-M beats MA-L, MA-S beats MA-M.
		{"00:aa:14:01:02:03", "Example Dahua Technology (MA-M block)", "Dahua", Strong, false},
		{"00:aa:14:01:a2:03", "Example Ring LLC (MA-S block)", "Ring", Strong, false},
		{"00:aa:14:f1:02:03", "Generic Networks Inc.", "", "", false},
		{"00:bb:00:01:02:03", "", "", "", false},
		// Locally administered: no vendor, even if the prefix were registered.
		{"02:aa:11:01:02:03", "", "", "", true},
		{"da:a1:19:01:02:03", "", "", "", true},
	}
	for _, tt := range tests {
		got := db.Lookup(mac(tt.mac))
		if got.Org != tt.org || got.Brand != tt.brand || got.Category != tt.category || got.Randomized != tt.random {
			t.Errorf("Lookup(%s) = %+v, want org %q brand %q category %q random %v",
				tt.mac, got, tt.org, tt.brand, tt.category, tt.random)
		}
	}
}

func TestUnmatchedVendorPatterns(t *testing.T) {
	got := testDB(t).UnmatchedVendorPatterns()
	if len(got) != 1 || got[0] != "Axis: Axis" {
		t.Errorf("unmatched = %q, want [Axis: Axis]", got)
	}
}

func TestBadCategoryRejected(t *testing.T) {
	if _, err := parseVendors([]byte(`vendors: [{name: X, category: huge, match: [X]}]`)); err == nil {
		t.Error("unknown category accepted")
	}
}

// TestEmbeddedData checks the real embedded files. Every camera-vendor entry must
// match an organization in the IEEE registry, so no vendor name is invented.
func TestEmbeddedData(t *testing.T) {
	db, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if db.Size() == 0 {
		t.Skip("data/oui.csv is empty; run `go run ./scripts/update-oui` to fetch the IEEE registry")
	}
	if db.Size() < 30000 {
		t.Errorf("registry has only %d prefixes; expected the full IEEE registry", db.Size())
	}
	if missing := db.UnmatchedVendorPatterns(); len(missing) > 0 {
		t.Errorf("camera_vendors.yaml entries that match no IEEE organization:\n  %s", strings.Join(missing, "\n  "))
	}

	// A "strong" match weighs heavily in scoring, so each strong pattern must stay
	// narrow: a handful of organization spellings of one company, not a common word.
	for _, r := range db.vendors {
		if r.category != Strong {
			continue
		}
		for _, p := range r.patterns {
			var hits []string
			for _, m := range db.byBits {
				for _, org := range m {
					if p.re.MatchString(org) && !slices.Contains(hits, org) {
						hits = append(hits, org)
					}
				}
			}
			if len(hits) > 5 {
				t.Errorf("strong pattern %q matches %d organizations; narrow it: %q", p.raw, len(hits), hits)
			}
		}
	}

	// Real registry names that look like camera brands but are other companies.
	for _, org := range []string{
		"Shanghai Dahua Scale Factory",
		"Blink Services AB",
		"RING ACCESS, INC.",
		"Triple Ring Technologies, Inc.",
		"JOREX LOREX INDIA PRIVATE LIMITED",
		"Hanwha NxMD (Thailand) Co., Ltd.",
		"Align Engineering LLC",
	} {
		if brand, _ := db.Classify(org); brand != "" {
			t.Errorf("%q classified as %s", org, brand)
		}
	}
}
