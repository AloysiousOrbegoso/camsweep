// Command update-oui refreshes data/oui.csv from the IEEE registration
// authority. Run it manually from the repository root:
//
//	go run ./scripts/update-oui
//
// CamSweep never downloads anything at runtime; this script is the only place
// the registry is fetched. Registrant street addresses are dropped, so the
// output is just "prefix,organization".
package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"
)

// Registries, from https://standards.ieee.org/products-programs/regauth/.
var sources = []struct {
	name, url string
	hexLen    int // length of the assignment in hex digits
}{
	{"MA-L", "https://standards-oui.ieee.org/oui/oui.csv", 6},
	{"MA-M", "https://standards-oui.ieee.org/oui28/mam.csv", 7},
	{"MA-S", "https://standards-oui.ieee.org/oui36/oui36.csv", 9},
	{"IAB", "https://standards-oui.ieee.org/iab/iab.csv", 9},
}

const output = "data/oui.csv"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "update-oui:", err)
		os.Exit(1)
	}
}

func run() error {
	if _, err := os.Stat("data/data.go"); err != nil {
		return fmt.Errorf("run this from the repository root")
	}
	client := &http.Client{Timeout: 2 * time.Minute}
	rows := map[string]string{}
	for _, s := range sources {
		n, err := fetch(client, s.url, s.hexLen, rows)
		if err != nil {
			return fmt.Errorf("%s (%s): %w", s.name, s.url, err)
		}
		fmt.Printf("%s: %d assignments\n", s.name, n)
	}

	prefixes := make([]string, 0, len(rows))
	for p := range rows {
		prefixes = append(prefixes, p)
	}
	slices.Sort(prefixes)

	tmp := output + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	w := csv.NewWriter(f)
	_ = w.Write([]string{"prefix", "organization"})
	for _, p := range prefixes {
		_ = w.Write([]string{p, rows[p]})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, output); err != nil {
		return err
	}
	fmt.Printf("wrote %d prefixes to %s\n", len(prefixes), output)
	return nil
}

func fetch(client *http.Client, url string, hexLen int, rows map[string]string) (int, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", "camsweep-update-oui/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("HTTP %s", resp.Status)
	}
	r := csv.NewReader(resp.Body)
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	header := true
	n := 0
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return n, err
		}
		if header {
			header = false
			continue
		}
		if len(rec) < 3 {
			continue
		}
		prefix := strings.ToUpper(strings.TrimSpace(rec[1]))
		org := strings.Join(strings.Fields(rec[2]), " ")
		if len(prefix) != hexLen || org == "" {
			continue
		}
		rows[prefix] = org
		n++
	}
	if n == 0 {
		return 0, fmt.Errorf("no assignments found; the file format may have changed")
	}
	return n, nil
}
