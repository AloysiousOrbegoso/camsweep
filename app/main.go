// Command app is the CamSweep desktop window. It shows what the packages in
// internal/ find; it does no scanning of its own.
package main

import (
	"embed"
	"fmt"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

// version is set by the release build with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	app := &App{}
	err := wails.Run(&options.App{
		Title:       "CamSweep",
		Width:       960,
		Height:      720,
		MinWidth:    480,
		MinHeight:   480,
		AssetServer: &assetserver.Options{Assets: assets},
		OnStartup:   app.startup,
		OnShutdown:  app.shutdown,
		Bind:        []any{app},
		// EnableFraudulentWebsiteDetection stays false: turning it on would
		// have WebView2 check addresses with Microsoft SmartScreen.
		Windows: &windows.Options{Theme: windows.SystemDefault},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "camsweep:", err)
		os.Exit(1)
	}
}
