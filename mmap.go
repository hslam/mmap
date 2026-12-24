// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

// Package mmap provides a way to memory-map a file.
package mmap

import (
	"os"
)

// Prot is the protection flag.
type Prot int

const (
	// READ represents the read prot
	READ Prot = 1 << iota
	// WRITE represents the write prot
	WRITE
	// COPY represents the copy prot. Use READ|WRITE|COPY for a writable
	// private copy on all targets. Changes are never saved to the file.
	// READ|COPY is read-only on Linux and macOS, but writable on Windows.
	COPY
	// EXEC represents the exec prot
	EXEC
)

// Fd returns the integer file descriptor referencing the open file.
// The file descriptor is valid only until f.Close is called or f is garbage collected.
func Fd(f *os.File) int {
	return int(f.Fd())
}

// Fsize returns the file size.
// It returns 0 if f.Stat fails or the size does not fit in an int.
func Fsize(f *os.File) int {
	info, err := f.Stat()
	if err != nil {
		return 0
	}
	size := info.Size()
	if int64(int(size)) != size {
		return 0
	}
	return int(size)
}

// ProtFlags returns prot and flags by Prot p.
func ProtFlags(p Prot) (prot int, flags int) {
	return protFlags(p)
}

// Open maps length bytes from file descriptor fd at offset with protection p.
// WRITE without COPY requires fd to be open for writing.
// On native Unix targets, Open does not extend the file. See Mmap for
// behavior when mapping past EOF.
// On emulated targets (aix, illumos, and solaris), keep
// the file open until Munmap returns.
// On Windows, Linux, and macOS, offset must be aligned
// (offset == Offset(offset)), or Open returns syscall.EINVAL.
func Open(fd int, offset int64, length int, p Prot) (data []byte, err error) {
	prot, flags := ProtFlags(p)
	return Mmap(fd, offset, length, prot, flags)
}

// Mmap maps length bytes from file descriptor fd at offset using prot and
// flags from ProtFlags. On emulated targets, keep the file open until
// Munmap returns.
// A shared writable mapping (WRITE without COPY) requires fd to be open
// for writing.
// On native Unix targets, Mmap does not extend the file. If the file is
// shorter than offset+length, extend it first (for example, with Truncate).
// Within the last page, bytes past EOF are not stored in the file.
// Accessing a page entirely past EOF may raise SIGBUS.
// On Windows, Linux, and macOS, offset must be aligned
// (offset == Offset(offset)), or Mmap returns syscall.EINVAL.
// Other native Unix targets may accept an unaligned offset.
// Emulated targets do not require alignment.
func Mmap(fd int, offset int64, length int, prot int, flags int) (data []byte, err error) {
	return mmap(fd, offset, length, prot, flags)
}

// Msync writes changes in b to the file, except for COPY mappings.
// On native Unix targets, Msync may succeed even when part of b lies past
// EOF, without extending the file or writing bytes past EOF.
// It returns syscall.EINVAL if b is empty. On Windows and emulated targets,
// it also returns syscall.EINVAL unless b is the full slice returned by
// Open or Mmap (not a sub-slice).
// On Linux and macOS, Msync returns syscall.EINVAL if the start of b is not
// page-aligned. Other native Unix targets may differ.
// On emulated targets, only WRITE mappings without COPY are written back,
// and any write error is returned.
// Modifying overlapping regions of the same file through multiple mappings
// is not supported on emulated targets, even with sequential writes.
// For example, suppose a file holds "00" and A and B both map it.
// A changes the first byte to '1', and B changes the second byte to '2'.
// After both call Msync, the file holds "12". Neither sees the other's change.
// A still sees "10", and B still sees "02".
func Msync(b []byte) (err error) {
	return msync(b)
}

// Munmap unmaps b, which must be a slice returned by Open or Mmap.
// On emulated targets, it first writes changes as Msync does, always
// releases the mapping, and returns any write error.
func Munmap(b []byte) (err error) {
	return munmap(b)
}
