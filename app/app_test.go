package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AloysiousOrbegoso/camsweep/internal/report"
	"github.com/AloysiousOrbegoso/camsweep/internal/wifi"
)

func TestSaveFormats(t *testing.T) {
	network := &report.Result{Version: "test"}
	nearby := &wifi.Result{Networks: []wifi.Network{{SSID: "Example", BSSID: "00:00:5e:00:53:01"}}}

	for format := range exportFormats {
		t.Run(format, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "report")
			if err := save(path, format, network, nearby); err != nil {
				t.Fatal(err)
			}
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(b), "Example") {
				t.Errorf("report does not list the network:\n%s", b)
			}
			if format == "json" && !json.Valid(b) {
				t.Errorf("invalid JSON:\n%s", b)
			}
		})
	}
}

func TestOneScanAtATime(t *testing.T) {
	a := &App{ctx: context.Background()}

	ctx, done, err := a.begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := a.begin(); err == nil {
		t.Fatal("a second scan started while one was running")
	}
	a.Cancel()
	if ctx.Err() == nil {
		t.Error("Cancel did not stop the scan")
	}
	done()

	_, done, err = a.begin()
	if err != nil {
		t.Fatalf("scan after the first finished: %v", err)
	}
	done()
}
