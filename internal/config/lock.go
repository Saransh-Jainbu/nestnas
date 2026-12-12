package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

var ErrLocked = errors.New("settings are already in use")

// Lock prevents a second process from reading or changing the same settings while
// NestNAS is running or a password reset is in progress.
type Lock struct {
	file   *os.File
	unlock func(*os.File) error
	once   sync.Once
	err    error
}

// AcquireLock locks an existing settings directory without creating it.
func AcquireLock(dir string) (*Lock, error) {
	f, err := os.OpenFile(filepath.Join(dir, "nestnas.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	unlock, err := lockFile(f)
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	return &Lock{file: f, unlock: unlock}, nil
}

// Close releases the settings lock.
func (l *Lock) Close() error {
	l.once.Do(func() {
		if err := l.unlock(l.file); err != nil {
			l.err = err
		}
		if err := l.file.Close(); err != nil && l.err == nil {
			l.err = err
		}
	})
	return l.err
}

func lockedError(err error) error {
	return fmt.Errorf("%w: %v", ErrLocked, err)
}
