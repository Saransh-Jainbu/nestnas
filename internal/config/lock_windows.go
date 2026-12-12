//go:build windows

package config

import (
	"os"
	"syscall"
	"unsafe"
)

const (
	lockfileExclusive       = 0x00000002
	lockfileFailImmediately = 0x00000001
	errorLockViolation      = syscall.Errno(33)
)

type lockOverlapped struct {
	internal     uintptr
	internalHigh uintptr
	offset       uint32
	offsetHigh   uint32
	event        syscall.Handle
}

var (
	kernel32       = syscall.NewLazyDLL("kernel32.dll")
	lockFileExProc = kernel32.NewProc("LockFileEx")
	unlockFileProc = kernel32.NewProc("UnlockFileEx")
)

func lockFile(f *os.File) (func(*os.File) error, error) {
	overlapped := new(lockOverlapped)
	result, _, callErr := lockFileExProc.Call(
		uintptr(syscall.Handle(f.Fd())),
		uintptr(lockfileExclusive|lockfileFailImmediately),
		0,
		1,
		0,
		uintptr(unsafe.Pointer(overlapped)),
	)
	if result == 0 {
		if errno, ok := callErr.(syscall.Errno); ok && errno == errorLockViolation {
			return nil, lockedError(callErr)
		}
		if callErr == nil {
			return nil, syscall.EINVAL
		}
		return nil, callErr
	}
	return func(f *os.File) error {
		result, _, callErr := unlockFileProc.Call(
			uintptr(syscall.Handle(f.Fd())),
			0,
			1,
			0,
			uintptr(unsafe.Pointer(overlapped)),
		)
		if result == 0 {
			if callErr == nil {
				return syscall.EINVAL
			}
			return callErr
		}
		return nil
	}, nil
}
