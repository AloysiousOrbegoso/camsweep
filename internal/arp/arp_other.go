//go:build !linux && !darwin && !windows

package arp

import (
	"context"
	"errors"
)

func readTable(context.Context) ([]Entry, error) {
	return nil, errors.New("reading the neighbor table is not supported on this OS")
}
