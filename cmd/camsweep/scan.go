package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"time"

	"github.com/spf13/cobra"

	"github.com/AloysiousOrbegoso/camsweep/internal/report"
	"github.com/AloysiousOrbegoso/camsweep/internal/scan"
)

func runScan(cmd *cobra.Command, opts scanOptions) error {
	if opts.timeout <= 0 {
		return errors.New("--timeout must be positive, e.g. 60s")
	}
	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, opts.timeout)
	defer cancel()

	sopts := scan.Options{Iface: opts.iface, CIDR: opts.cidr, ReverseDNS: opts.rdns}
	if opts.verbose {
		sopts.Progress = progressPrinter(cmd)
	}
	res, err := scan.Run(ctx, sopts)
	if errors.Is(err, context.Canceled) {
		return errors.New("scan cancelled")
	}
	if err != nil {
		return err
	}

	r := report.Build(version, res)
	if opts.json {
		return report.WriteJSON(cmd.OutOrStdout(), r)
	}
	return report.WriteText(cmd.OutOrStdout(), r)
}

// progressPrinter prints a line when a stage starts and then at most every 2 s.
func progressPrinter(cmd *cobra.Command) func(scan.Progress) {
	var (
		mu    sync.Mutex
		stage string
		last  time.Time
	)
	w := cmd.ErrOrStderr()
	return func(p scan.Progress) {
		mu.Lock()
		defer mu.Unlock()
		if p.Stage != stage {
			stage, last = p.Stage, time.Now()
			fmt.Fprintf(w, "%s...\n", upperFirst(p.Stage))
			return
		}
		if time.Since(last) >= 2*time.Second && p.Total > 0 {
			last = time.Now()
			fmt.Fprintf(w, "  %d%%\n", p.Done*100/p.Total)
		}
	}
}

func upperFirst(s string) string {
	if s == "" {
		return s
	}
	return string(s[0]-'a'+'A') + s[1:]
}
