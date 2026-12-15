//go:build !windows && !linux

package wifi

import "context"

func currentName(context.Context) string { return "" }
