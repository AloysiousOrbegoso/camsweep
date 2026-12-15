//go:build !windows && !linux && !darwin

package wifi

import (
	"context"
	"errors"
)

func scanOS(context.Context) (Raw, error) {
	return Raw{}, errors.New("listing Wi-Fi networks is not supported on this system")
}
