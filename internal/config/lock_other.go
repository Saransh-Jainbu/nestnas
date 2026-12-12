//go:build !linux && !darwin && !windows

package config

import (
	"errors"
	"os"
)

func lockFile(*os.File) (func(*os.File) error, error) {
	return nil, errors.New("settings locks are not supported on this operating system")
}
