//go:build linux || darwin

package config

import (
	"os"
	"syscall"
)

func lockFile(f *os.File) (func(*os.File) error, error) {
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		if err == syscall.EWOULDBLOCK || err == syscall.EAGAIN {
			return nil, lockedError(err)
		}
		return nil, err
	}
	return func(f *os.File) error {
		return syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	}, nil
}
