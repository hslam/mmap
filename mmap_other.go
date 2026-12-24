// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

// +build !darwin,!linux,!windows,!dragonfly,!freebsd,!netbsd,!openbsd

package mmap

import (
	"errors"
	"io"
	"math"
	"os"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"
)

var (
	buffers = sync.Map{}
	assign  int32
)

var errPastEOF = errors.New("mmap: mapping extends past end of file")

func assignPool(size int) *sync.Pool {
	for {
		if p, ok := buffers.Load(size); ok {
			return p.(*sync.Pool)
		}
		if atomic.CompareAndSwapInt32(&assign, 0, 1) {
			var pool = &sync.Pool{New: func() interface{} {
				return make([]byte, size)
			}}
			buffers.Store(size, pool)
			atomic.StoreInt32(&assign, 0)
			return pool
		}
	}
}

// Offset returns the valid offset.
func Offset(offset int64) int64 {
	pageSize := int64(os.Getpagesize())
	return offset / pageSize * pageSize
}

func protFlags(p Prot) (prot int, flags int) {
	return int(p &^ COPY), int(p & COPY)
}

type mmapper struct {
	sync.Mutex
	active map[*byte]*f
}

type f struct {
	mu     sync.Mutex
	fd     int
	offset int64
	buf    []byte
	synced []byte
}

func (f *f) writeChanges() error {
	for i := 0; i < len(f.synced); {
		if f.buf[i] == f.synced[i] {
			i++
			continue
		}
		start := i
		for i < len(f.synced) && f.buf[i] != f.synced[i] {
			i++
		}
		n, err := syscall.Pwrite(f.fd, f.buf[start:i], f.offset+int64(start))
		if n > 0 {
			copy(f.synced[start:start+n], f.buf[start:start+n])
		}
		if err != nil {
			return err
		}
		if n != i-start {
			return io.ErrShortWrite
		}
	}
	return nil
}

func (m *mmapper) Mmap(fd int, offset int64, length int, prot int, flags int) (data []byte, err error) {
	if length <= 0 || offset < 0 || offset > math.MaxInt64-int64(length) {
		return nil, syscall.EINVAL
	}
	var stat syscall.Stat_t
	if err := syscall.Fstat(fd, &stat); err != nil {
		return nil, err
	}
	if offset+int64(length) > stat.Size {
		return nil, errPastEOF
	}
	writeback := Prot(prot)&WRITE != 0 && Prot(flags)&COPY == 0
	if writeback {
		// Use a zero-byte Pwrite to check whether fd is open for writing before
		// allocating and reading. Fstat already validated fd, so translate EBADF
		// to EACCES to match mmap(2) for shared writable mappings.
		if _, err := syscall.Pwrite(fd, nil, offset); err != nil {
			if err == syscall.EBADF {
				return nil, syscall.EACCES
			}
			return nil, err
		}
	}
	pool := assignPool(length)
	buf := pool.Get().([]byte)
	for read := 0; read < length; {
		n, err := syscall.Pread(fd, buf[read:], offset+int64(read))
		if err != nil {
			pool.Put(buf)
			return nil, err
		}
		if n == 0 {
			pool.Put(buf)
			return nil, errPastEOF
		}
		read += n
	}
	var sl = struct {
		addr uintptr
		len  int
		cap  int
	}{uintptr(unsafe.Pointer(&buf[0])), length, length}
	b := *(*[]byte)(unsafe.Pointer(&sl))
	mapping := &f{fd: fd, offset: offset, buf: b}
	if writeback {
		mapping.synced = pool.Get().([]byte)
		copy(mapping.synced, b)
	}
	p := &b[cap(b)-1]
	m.Lock()
	defer m.Unlock()
	m.active[p] = mapping
	return b, nil
}

func (m *mmapper) Msync(b []byte) (err error) {
	return m.sync(b, false)
}

func (m *mmapper) Munmap(data []byte) (err error) {
	return m.sync(data, true)
}

func (m *mmapper) sync(b []byte, unmap bool) (err error) {
	if len(b) == 0 || len(b) != cap(b) {
		return syscall.EINVAL
	}
	p := &b[cap(b)-1]
	m.Lock()
	f := m.active[p]
	m.Unlock()
	if f == nil {
		return syscall.EINVAL
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.buf == nil || &f.buf[0] != &b[0] {
		return syscall.EINVAL
	}
	err = f.writeChanges()
	if !unmap {
		return err
	}
	m.Lock()
	delete(m.active, p)
	m.Unlock()
	pool := assignPool(cap(f.buf))
	if f.synced != nil {
		pool.Put(f.synced)
	}
	pool.Put(f.buf)
	f.buf = nil
	return err
}

var mapper = &mmapper{
	active: make(map[*byte]*f),
}

func mmap(fd int, offset int64, length int, prot int, flags int) (data []byte, err error) {
	return mapper.Mmap(fd, offset, length, prot, flags)
}

func msync(b []byte) (err error) {
	return mapper.Msync(b)
}

func munmap(b []byte) (err error) {
	return mapper.Munmap(b)
}
