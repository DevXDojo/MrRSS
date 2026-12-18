//go:build !windows

package update

import (
	"context"
	"errors"
)

func startWindowsInstaller(context.Context, string, string) error {
	return errors.New("Windows updates unavailable on this platform")
}
