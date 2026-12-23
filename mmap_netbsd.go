// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package mmap

import (
	"syscall"
	"unsafe"
)

// Package syscall omits SYS_MSYNC on NetBSD and MS_SYNC on netbsd/arm.
const (
	sysMsync = 277 // SYS___msync13
	msSync   = 0x4
)

// msyncCall issues a direct msync(2) syscall. b must be non-empty.
func msyncCall(b []byte) syscall.Errno {
	_, _, errno := syscall.Syscall(sysMsync, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), msSync)
	return errno
}
