package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/AloysiousOrbegoso/camsweep/internal/netinfo"
	"github.com/AloysiousOrbegoso/camsweep/internal/report"
	"github.com/AloysiousOrbegoso/camsweep/internal/scan"
	"github.com/AloysiousOrbegoso/camsweep/internal/wifi"
)

const (
	scanTimeout = 60 * time.Second
	wifiTimeout = 30 * time.Second
	stageWifi   = "checking Wi-Fi"
)

// App holds the methods the window can call. The last results stay here so
// that saving a report never depends on data sent back by the window.
type App struct {
	ctx context.Context

	mu     sync.Mutex
	cancel context.CancelFunc // set while a scan is running
	last   *report.Result
	nearby *wifi.Result
}

// NetworkInfo is what the home screen shows about the current network.
type NetworkInfo struct {
	Interface string   `json:"interface"`
	Address   string   `json:"address"`
	Router    string   `json:"router"` // empty if unknown
	WifiName  string   `json:"wifiName"`
	Ranges    string   `json:"ranges"`
	PartOf    string   `json:"partOf"` // the whole network, when only part of it is scanned
	Addresses int      `json:"addresses"`
	Notes     []string `json:"notes"`
	Error     string   `json:"error"`
}

// ScanResult is what one scan button produced.
type ScanResult struct {
	View         report.View `json:"view"`
	NetworkError string      `json:"networkError"`
	WifiError    string      `json:"wifiError"`
	Cancelled    bool        `json:"cancelled"`
}

type progressEvent struct {
	Stage string `json:"stage"`
	Done  int    `json:"done"`
	Total int    `json:"total"`
}

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

func (a *App) shutdown(context.Context) { a.Cancel() }

// Version returns the build version.
func (a *App) Version() string { return version }

// Network describes the connected network without scanning it.
func (a *App) Network() NetworkInfo {
	ctx, done := context.WithTimeout(a.ctx, 5*time.Second)
	defer done()

	out := NetworkInfo{Notes: []string{}, WifiName: wifi.CurrentName(ctx)}
	info, err := netinfo.Detect("")
	if err != nil {
		out.Error = err.Error()
		return out
	}
	out.Interface = info.Interface
	out.Address = info.Addr.String()
	if info.Gateway.IsValid() {
		out.Router = info.Gateway.String()
	}

	plan, err := netinfo.PlanScan(info, "")
	if err != nil {
		out.Error = err.Error()
		return out
	}
	ranges := make([]string, len(plan.Ranges))
	for i, r := range plan.Ranges {
		ranges[i] = r.String()
	}
	out.Ranges = strings.Join(ranges, ", ")
	if info.Prefix.Bits() < netinfo.MaxScanBits {
		out.PartOf = info.Prefix.Masked().String()
	}
	out.Addresses = plan.Size()
	out.Notes = append(out.Notes, plan.Notes...)
	return out
}

// begin claims the single scan slot. The returned func releases it.
func (a *App) begin() (context.Context, func(), error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		return nil, nil, errors.New("a scan is already running")
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.cancel = cancel
	return ctx, func() {
		cancel()
		a.mu.Lock()
		a.cancel = nil
		a.mu.Unlock()
	}, nil
}

// Cancel stops the running scan, if any.
func (a *App) Cancel() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		a.cancel()
	}
}

func (a *App) keep(network *report.Result, nearby *wifi.Result) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.last, a.nearby = network, nearby
}

func (a *App) results() (*report.Result, *wifi.Result) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.last, a.nearby
}

// ScanNetwork scans the connected network, then the nearby Wi-Fi networks.
// A cancelled scan leaves the previous results as they were.
func (a *App) ScanNetwork() (ScanResult, error) {
	ctx, done, err := a.begin()
	if err != nil {
		return ScanResult{}, err
	}
	defer done()

	var out ScanResult
	scanCtx, stop := context.WithTimeout(ctx, scanTimeout)
	found, scanErr := scan.Run(scanCtx, scan.Options{Progress: a.progress()})
	stop()
	if ctx.Err() != nil {
		return ScanResult{View: report.NewView(nil, nil), Cancelled: true}, nil
	}

	var network *report.Result
	if scanErr != nil {
		out.NetworkError = scanErr.Error()
	} else {
		built := report.Build(version, found)
		network = &built
	}

	nearby, wifiErr := a.scanWifi(ctx)
	switch {
	case ctx.Err() != nil:
		out.WifiError = "The Wi-Fi check was cancelled."
	case wifiErr != nil:
		out.WifiError = wifiErr.Error()
	}

	a.keep(network, nearby)
	out.View = report.NewView(network, nearby)
	return out, nil
}

// ScanWifi lists nearby Wi-Fi networks and keeps any network results.
func (a *App) ScanWifi() (ScanResult, error) {
	ctx, done, err := a.begin()
	if err != nil {
		return ScanResult{}, err
	}
	defer done()

	nearby, wifiErr := a.scanWifi(ctx)
	if ctx.Err() != nil {
		return ScanResult{View: report.NewView(nil, nil), Cancelled: true}, nil
	}

	network, _ := a.results()
	a.keep(network, nearby)
	out := ScanResult{View: report.NewView(network, nearby)}
	if wifiErr != nil {
		out.WifiError = wifiErr.Error()
	}
	return out, nil
}

func (a *App) scanWifi(ctx context.Context) (*wifi.Result, error) {
	runtime.EventsEmit(a.ctx, "progress", progressEvent{Stage: stageWifi})
	ctx, stop := context.WithTimeout(ctx, wifiTimeout)
	defer stop()
	res, err := wifi.Scan(ctx)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// progress returns a callback that forwards scan progress to the window, at
// most ten times a second within one stage. The scan calls it from several
// goroutines.
func (a *App) progress() func(scan.Progress) {
	var (
		mu    sync.Mutex
		stage string
		sent  time.Time
	)
	return func(p scan.Progress) {
		mu.Lock()
		defer mu.Unlock()
		if p.Stage == stage && p.Done < p.Total && time.Since(sent) < 100*time.Millisecond {
			return
		}
		stage, sent = p.Stage, time.Now()
		runtime.EventsEmit(a.ctx, "progress", progressEvent{Stage: p.Stage, Done: p.Done, Total: p.Total})
	}
}

var exportFormats = map[string]struct {
	ext    string
	filter runtime.FileFilter
}{
	"html": {"html", runtime.FileFilter{DisplayName: "Web page (*.html)", Pattern: "*.html"}},
	"text": {"txt", runtime.FileFilter{DisplayName: "Text (*.txt)", Pattern: "*.txt"}},
	"json": {"json", runtime.FileFilter{DisplayName: "JSON (*.json)", Pattern: "*.json"}},
}

// Export asks where to save the last results and writes them there. It returns
// the chosen path, or "" if the user closed the dialog.
func (a *App) Export(format string) (string, error) {
	f, ok := exportFormats[format]
	if !ok {
		return "", fmt.Errorf("unknown report format %q", format)
	}
	network, nearby := a.results()
	if network == nil && nearby == nil {
		return "", errors.New("there are no results to save yet")
	}

	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Save the CamSweep report",
		DefaultFilename: "camsweep-report-" + time.Now().Format("2006-01-02") + "." + f.ext,
		Filters:         []runtime.FileFilter{f.filter},
	})
	if err != nil {
		return "", fmt.Errorf("open the save dialog: %w", err)
	}
	if path == "" {
		return "", nil
	}
	if err := save(path, format, network, nearby); err != nil {
		return "", err
	}
	return path, nil
}

// save writes a report readable by the current user only: it lists the
// devices and networks around them.
func save(path, format string, network *report.Result, nearby *wifi.Result) (err error) {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	defer func() {
		if cerr := file.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("save %s: %w", path, cerr)
		}
	}()
	return write(file, format, network, nearby)
}

func write(w io.Writer, format string, network *report.Result, nearby *wifi.Result) error {
	var err error
	switch format {
	case "html":
		err = report.WriteHTML(w, network, nearby)
	case "json":
		err = report.WriteCombinedJSON(w, network, nearby)
	case "text":
		err = writeText(w, network, nearby)
	default:
		return fmt.Errorf("unknown report format %q", format)
	}
	if err != nil {
		return fmt.Errorf("write the report: %w", err)
	}
	return nil
}

func writeText(w io.Writer, network *report.Result, nearby *wifi.Result) error {
	if network != nil {
		if err := report.WriteText(w, *network); err != nil {
			return err
		}
	}
	if nearby == nil {
		return nil
	}
	if network != nil {
		if _, err := io.WriteString(w, "\n"); err != nil {
			return err
		}
	}
	return report.WriteWifiText(w, *nearby)
}
