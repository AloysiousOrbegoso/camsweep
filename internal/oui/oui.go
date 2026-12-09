package oui

import (
	"encoding/csv"
	"fmt"
	"io"
	"net"
	"regexp"
	"strconv"

	"go.yaml.in/yaml/v3"

	"github.com/AloysiousOrbegoso/camsweep/data"
)

// Vendor categories from camera_vendors.yaml.
const (
	Strong = "strong" // makes cameras or video recorders
	Medium = "medium" // chips common in cheap cameras, also in plugs and bulbs
	Low    = "low"    // general brands that also sell cameras
)

// Vendor is what a hardware address says about a device.
type Vendor struct {
	Org        string // IEEE organization name; empty if unknown or randomized
	Brand      string // camera-vendor name from camera_vendors.yaml, if matched
	Category   string // Strong, Medium, Low or empty
	Randomized bool   // locally administered address, usually a phone or laptop privacy feature
}

// DB looks up hardware-address prefixes.
type DB struct {
	byBits  map[int]map[uint64]string // prefix length in bits (36, 28, 24) -> prefix -> org
	vendors []vendorRule
}

type vendorRule struct {
	name, category string
	patterns       []pattern
}

type pattern struct {
	raw string
	re  *regexp.Regexp
}

// Load reads the embedded registry and camera-vendor list.
func Load() (*DB, error) {
	f, err := data.FS.Open("oui.csv")
	if err != nil {
		return nil, fmt.Errorf("opening embedded oui.csv: %w", err)
	}
	defer f.Close()
	db, err := ParseRegistry(f)
	if err != nil {
		return nil, err
	}
	b, err := data.FS.ReadFile("camera_vendors.yaml")
	if err != nil {
		return nil, fmt.Errorf("opening embedded camera_vendors.yaml: %w", err)
	}
	if db.vendors, err = parseVendors(b); err != nil {
		return nil, err
	}
	return db, nil
}

// ParseRegistry reads "prefix,organization" rows. Prefixes are 6, 7 or 9 hex
// digits (24, 28 or 36 bits).
func ParseRegistry(r io.Reader) (*DB, error) {
	db := &DB{byBits: map[int]map[uint64]string{24: {}, 28: {}, 36: {}}}
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = 2
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parsing oui.csv: %w", err)
		}
		bits := len(rec[0]) * 4
		if db.byBits[bits] == nil {
			continue // header or malformed
		}
		v, err := strconv.ParseUint(rec[0], 16, 64)
		if err != nil {
			continue
		}
		db.byBits[bits][v] = rec[1]
	}
	return db, nil
}

func parseVendors(b []byte) ([]vendorRule, error) {
	var doc struct {
		Vendors []struct {
			Name     string   `yaml:"name"`
			Category string   `yaml:"category"`
			Match    []string `yaml:"match"`
		} `yaml:"vendors"`
	}
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("parsing camera_vendors.yaml: %w", err)
	}
	var rules []vendorRule
	for _, v := range doc.Vendors {
		switch v.Category {
		case Strong, Medium, Low:
		default:
			return nil, fmt.Errorf("camera_vendors.yaml: %s has unknown category %q", v.Name, v.Category)
		}
		rule := vendorRule{name: v.Name, category: v.Category}
		for _, m := range v.Match {
			rule.patterns = append(rule.patterns, pattern{raw: m, re: wordPattern(m)})
		}
		rules = append(rules, rule)
	}
	return rules, nil
}

// wordPattern matches s as whole words, ignoring case, so "Ring" does not match
// "Engineering" and "Axis" does not match "Taxis".
func wordPattern(s string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)(^|[^\pL\pN])` + regexp.QuoteMeta(s) + `($|[^\pL\pN])`)
}

// Size is the number of registry prefixes loaded.
func (db *DB) Size() int {
	n := 0
	for _, m := range db.byBits {
		n += len(m)
	}
	return n
}

// IsRandomized reports whether mac is locally administered (the second-least-
// significant bit of the first octet is set). Phones and laptops use such
// "private" addresses; they carry no vendor information.
func IsRandomized(mac net.HardwareAddr) bool {
	return len(mac) > 0 && mac[0]&0x02 != 0
}

// Lookup returns what mac's prefix says. The most specific registry (MA-S, then
// MA-M, then MA-L) wins.
func (db *DB) Lookup(mac net.HardwareAddr) Vendor {
	if len(mac) != 6 {
		return Vendor{}
	}
	if IsRandomized(mac) {
		return Vendor{Randomized: true}
	}
	var v uint64
	for _, b := range mac {
		v = v<<8 | uint64(b)
	}
	for _, bits := range []int{36, 28, 24} {
		if org, ok := db.byBits[bits][v>>(48-bits)]; ok {
			brand, cat := db.Classify(org)
			return Vendor{Org: org, Brand: brand, Category: cat}
		}
	}
	return Vendor{}
}

// Classify matches an organization name against camera_vendors.yaml and
// returns the brand and category, or empty strings.
func (db *DB) Classify(org string) (brand, category string) {
	for _, r := range db.vendors {
		for _, p := range r.patterns {
			if p.re.MatchString(org) {
				return r.name, r.category
			}
		}
	}
	return "", ""
}

// UnmatchedVendorPatterns lists camera_vendors.yaml entries that match no
// organization in the registry. It is used by tests to stop invented names.
func (db *DB) UnmatchedVendorPatterns() []string {
	var orgs []string
	for _, m := range db.byBits {
		for _, org := range m {
			orgs = append(orgs, org)
		}
	}
	var missing []string
	for _, r := range db.vendors {
		for _, p := range r.patterns {
			found := false
			for _, org := range orgs {
				if p.re.MatchString(org) {
					found = true
					break
				}
			}
			if !found {
				missing = append(missing, r.name+": "+p.raw)
			}
		}
	}
	return missing
}
