//go:build windows

package acbr

import "syscall"

func openLib(path string) (uintptr, error) {
	h, err := syscall.LoadLibrary(path)
	return uintptr(h), err
}

func closeLib(h uintptr) { syscall.FreeLibrary(syscall.Handle(h)) }
