package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"sync/atomic"
	"time"

	"github.com/spf13/cobra"

	"github.com/AloysiousOrbegoso/camsweep/internal/discover"
	"github.com/AloysiousOrbegoso/camsweep/internal/netinfo"
	"github.com/AloysiousOrbegoso/camsweep/internal/report"
)

func runScan(cmd *cobra.Command, opts scanOptions) error {
	if opts.timeout <= 0 {
		return errors.New("--timeout must be positive, e.g. 60s")
	}
	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, opts.timeout)
	defer cancel()

	info, err := netinfo.Detect(opts.iface)
	if err != nil {
		return err
	}
	plan, err := netinfo.PlanScan(info, opts.cidr)
	if err != nil {
		return err
	}

	logw := cmd.ErrOrStderr()
	var dopts discover.Options
	if opts.verbose {
		fmt.Fprintf(logw, "Scanning %d addresses on %s (%s)...\n", plan.Size(), info.Interface, info.Prefix)
		var done, total atomic.Int64
		dopts.Progress = func(d, t int) { done.Store(int64(d)); total.Store(int64(t)) }
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		go func() {
			for {
				select {
				case <-ticker.C:
					if t := total.Load(); t > 0 {
						fmt.Fprintf(logw, "  checked %d%%\n", done.Load()*100/t)
					}
				case <-ctx.Done():
					return
				}
			}
		}()
	}

	started := time.Now()
	res, err := discover.Run(ctx, info, plan, dopts)
	if errors.Is(err, context.Canceled) {
		return errors.New("scan cancelled")
	}
	if err != nil {
		return fmt.Errorf("scan failed: %w", err)
	}
	if opts.verbose {
		fmt.Fprintln(logw, "Reading this computer's neighbor table... done.")
	}

	r := report.Build(version, started, time.Since(started), info, plan, res)
	if opts.json {
		return report.WriteJSON(cmd.OutOrStdout(), r)
	}
	return report.WriteText(cmd.OutOrStdout(), r)
}
