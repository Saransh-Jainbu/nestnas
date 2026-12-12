//go:build darwin

package main

import (
	"os"
	"syscall"
	"unsafe"
)

func disableTerminalEcho() (func() error, error) {
	fd := uintptr(os.Stdin.Fd())
	var original syscall.Termios
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, uintptr(syscall.TIOCGETA), uintptr(unsafe.Pointer(&original)))
	if errno != 0 {
		return nil, errno
	}
	hidden := original
	hidden.Lflag &^= syscall.ECHO
	_, _, errno = syscall.Syscall(syscall.SYS_IOCTL, fd, uintptr(syscall.TIOCSETA), uintptr(unsafe.Pointer(&hidden)))
	if errno != 0 {
		return nil, errno
	}
	return func() error {
		_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, uintptr(syscall.TIOCSETA), uintptr(unsafe.Pointer(&original)))
		if errno != 0 {
			return errno
		}
		return nil
	}, nil
}
