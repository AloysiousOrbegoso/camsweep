package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/spf13/cobra"

	"github.com/AloysiousOrbegoso/camsweep/internal/report"
	"github.com/AloysiousOrbegoso/camsweep/internal/wifi"
)

const wifiTimeout = 30 * time.Second

type wifiScanner func(context.Context) (wifi.Result, error)

func newWifiCmd(scan wifiScanner) *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "wifi",
		Short: "List nearby Wi-Fi networks and flag suspicious ones (never joins them)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
			defer stop()
			ctx, cancel := context.WithTimeout(ctx, wifiTimeout)
			defer cancel()

			r, err := scan(ctx)
			switch {
			case errors.Is(err, context.DeadlineExceeded):
				return fmt.Errorf("wifi: the scan did not finish within %s", wifiTimeout)
			case err != nil:
				return fmt.Errorf("wifi: %w", err)
			case asJSON:
				return report.WriteWifiJSON(cmd.OutOrStdout(), r)
			}
			return report.WriteWifiText(cmd.OutOrStdout(), r)
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print results as JSON")
	return cmd
}
