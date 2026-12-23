// Copyright (c) 2020 Meng Huang (mhboy@outlook.com)
// This package is licensed under a MIT license that can be found in the LICENSE file.

package mmap

import (
	"io"
	"os"
	"runtime"
	"strconv"
	"syscall"
	"testing"
)

func TestFsize(t *testing.T) {
	file, err := os.Create(t.TempDir() + "/file")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := file.Truncate(10); err != nil {
		t.Fatal(err)
	}
	if _, err := file.Seek(3, io.SeekStart); err != nil {
		t.Fatal(err)
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 512; i++ {
			if size := Fsize(file); size != 10 {
				t.Errorf("Fsize = %d, want 10", size)
				return
			}
		}
	}()
	for i := 0; i < 512; i++ {
		if pos, err := file.Seek(0, io.SeekCurrent); err != nil || pos != 3 {
			t.Errorf("Seek(0, io.SeekCurrent) = %d, %v, want 3, nil", pos, err)
			break
		}
		runtime.Gosched()
	}
	<-done

	if size := Fsize(nil); size != 0 {
		t.Errorf("Fsize(nil) = %d, want 0", size)
	}
	if runtime.GOOS == "linux" && strconv.IntSize == 32 {
		if err := file.Truncate(1<<32 + 1); err != nil {
			t.Skip(err)
		}
		if size := Fsize(file); size != 0 {
			t.Errorf("Fsize = %d, want 0 on overflow", size)
		}
	}
}

func TestMmap(t *testing.T) {
	ProtFlags(READ | WRITE | COPY | EXEC)
	name := t.TempDir() + "/mmap"
	file, err := os.Create(name)
	if err != nil {
		t.Error(err)
	}
	defer file.Close()
	offset := Offset(int64(os.Getpagesize() * 64))
	size := 11
	file.Truncate(int64(size) + offset)
	file.Sync()
	if Fsize(file) != size+int(offset) {
		t.Error(Fsize(file), size+int(offset))
	}
	if b, err := Open(Fd(file), -offset, size, READ|WRITE); err == nil {
		Munmap(b)
		t.Fatal("Open succeeded with a negative offset")
	} else if err != syscall.EINVAL {
		t.Errorf("Open with a negative offset returned %v, want EINVAL", err)
	}
	m, err := Open(Fd(file), offset, size, READ|WRITE)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		if err := Msync(m[:1]); err != syscall.EINVAL {
			t.Errorf("Msync(m[:1]) = %v, want EINVAL", err)
		}
	}
	str := "Hello world"
	copy(m, []byte(str))
	if err := Msync(m); err != nil {
		t.Error(err)
	}
	buf := make([]byte, size)
	file.Seek(offset, os.SEEK_SET)
	file.Read(buf)
	if str != string(buf) {
		t.Errorf("%s!=%s", str, string(buf))
	}
	if err := Munmap(m); err != nil {
		t.Error(err)
	}
	Msync(m)
	file.Sync()
}

func TestMsyncEmpty(t *testing.T) {
	for _, b := range [][]byte{nil, make([]byte, 0, 1)} {
		if err := Msync(b); err != syscall.EINVAL {
			t.Errorf("Msync(empty slice with cap %d) = %v, want EINVAL", cap(b), err)
		}
	}
}

func BenchmarkMmap(b *testing.B) {
	name := b.TempDir() + "/mmap"
	file, err := os.Create(name)
	if err != nil {
		b.Error(err)
	}
	defer file.Close()
	size := 11
	file.Truncate(int64(size))
	if err := file.Sync(); err != nil {
		b.Fatal(err)
	}
	m, err := Open(Fd(file), 0, Fsize(file), READ|WRITE)
	if err != nil {
		b.Error(err)
	}
	str := "Hello world"
	for i := 0; i < b.N; i++ {
		copy(m, []byte(str))
		if err := Msync(m); err != nil {
			b.Error(err)
			break
		}
		if err := file.Sync(); err != nil {
			b.Error(err)
			break
		}
	}
	if err := Munmap(m); err != nil {
		b.Error(err)
	}
}
