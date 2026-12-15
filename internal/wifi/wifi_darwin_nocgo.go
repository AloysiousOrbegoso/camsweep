//go:build darwin && !cgo

package wifi

import (
	"context"
	"errors"
)

func scanOS(context.Context) (Raw, error) {
	return Raw{}, errors.New("this build cannot list Wi-Fi networks on macOS (it was built without cgo)")
}
