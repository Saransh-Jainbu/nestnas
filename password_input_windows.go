//go:build windows

package main

import (
	"os"
	"syscall"
)

var setConsoleModeProc = syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleMode")

func disableTerminalEcho() (func() error, error) {
	handle := syscall.Handle(os.Stdin.Fd())
	var original uint32
	if err := syscall.GetConsoleMode(handle, &original); err != nil {
		return nil, err
	}
	if err := setConsoleMode(handle, original&^0x0006); err != nil {
		return nil, err
	}
	return func() error {
		return setConsoleMode(handle, original)
	}, nil
}

func setConsoleMode(handle syscall.Handle, mode uint32) error {
	result, _, callErr := setConsoleModeProc.Call(uintptr(handle), uintptr(mode))
	if result == 0 {
		if errno, ok := callErr.(syscall.Errno); ok && errno != 0 {
			return errno
		}
		return syscall.EINVAL
	}
	return nil
}
