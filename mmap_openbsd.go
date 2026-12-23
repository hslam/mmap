// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

//go:build !mips64 && go1.17
// +build !mips64,go1.17

package mmap

import (
	"syscall"
	"unsafe"
)

//go:cgo_import_dynamic libc_msync msync "libc.so"

// OpenBSD 7.5+ rejects raw msync syscalls, so route through libc via
// syscall.syscall (as package syscall and golang.org/x/sys/unix do).
// mips64 and Go versions before 1.17 keep the raw syscall path.
//
//go:linkname syscall_syscall syscall.syscall
func syscall_syscall(fn, a1, a2, a3 uintptr) (r1, r2 uintptr, err syscall.Errno)

// libc_msync_trampoline_addr is initialized in mmap_openbsd.s.
var libc_msync_trampoline_addr uintptr

const ptrSize = unsafe.Sizeof(uintptr(0))

// msyncCall calls libc's msync(2). b must be non-empty.
func msyncCall(b []byte) syscall.Errno {
	_, _, errno := syscall_syscall(libc_msync_trampoline_addr, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), syscall.MS_SYNC)
	return errno
}
