// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

//go:build (darwin || linux || dragonfly || freebsd || openbsd) && (!openbsd || mips64 || !go1.17)
// +build darwin linux dragonfly freebsd openbsd
// +build !openbsd mips64 !go1.17

package mmap

import (
	"syscall"
	"unsafe"
)

// msyncCall issues a direct msync(2) syscall. b must be non-empty.
func msyncCall(b []byte) syscall.Errno {
	_, _, errno := syscall.Syscall(syscall.SYS_MSYNC, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), syscall.MS_SYNC)
	return errno
}
