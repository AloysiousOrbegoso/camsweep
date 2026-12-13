package main

import (
	"errors"
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

var errNotImplemented = errors.New("not implemented yet")

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "camsweep",
		Short: "Look for hidden cameras on the Wi-Fi network you are connected to",
		Long: `CamSweep looks for devices on your current network that behave like cameras,
and flags suspicious nearby Wi-Fi networks.

It only identifies devices. It never logs in, never views video and never sends
data off your machine. A clean result means nothing was found on the parts of
the network it could see, not that there are no cameras.`,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(newScanCmd(), newWifiCmd(), newVersionCmd())
	return root
}

type scanOptions struct {
	iface   string
	cidr    string
	timeout time.Duration
	json    bool
	verbose bool
	rdns    bool
}

func newScanCmd() *cobra.Command {
	var opts scanOptions
	cmd := &cobra.Command{
		Use:   "scan",
		Short: "Scan the network you are connected to for camera-like devices",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runScan(cmd, opts)
		},
	}
	f := cmd.Flags()
	f.StringVar(&opts.iface, "iface", "", "network interface to scan (default: the one with the default route)")
	f.StringVar(&opts.cidr, "cidr", "", "IPv4 range to scan, e.g. 192.168.1.0/24 (default: the interface's subnet, capped at /22)")
	f.DurationVar(&opts.timeout, "timeout", 60*time.Second, "overall scan time limit")
	f.BoolVar(&opts.json, "json", false, "print results as JSON")
	f.BoolVar(&opts.verbose, "verbose", false, "print progress and per-host details")
	f.BoolVar(&opts.rdns, "reverse-dns", false, "ask your router for device names; the router may pass the question to a server outside your network")
	return cmd
}

func newWifiCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "wifi",
		Short: "List nearby Wi-Fi networks and flag suspicious ones (never joins them)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return fmt.Errorf("wifi: %w", errNotImplemented)
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print results as JSON")
	return cmd
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the CamSweep version",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintf(cmd.OutOrStdout(), "camsweep %s\n", version)
		},
	}
}
