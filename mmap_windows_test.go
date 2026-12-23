package mmap

import (
	"os"
	"syscall"
	"testing"
)

func TestMmapFailureClosesHandle(t *testing.T) {
	file, err := os.Create(t.TempDir() + "/file")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := file.Truncate(2); err != nil {
		t.Fatal(err)
	}
	// Requesting a writable view of a read-only mapping makes MapViewOfFile fail after CreateFileMapping succeeds.
	// Truncate(0) fails on Windows if the mapping handle leaks.
	if b, err := Mmap(Fd(file), 0, 1, PAGE_READONLY, FILE_MAP_WRITE); err == nil {
		Munmap(b)
		t.Fatal("Mmap created a writable view of a read-only mapping")
	}
	if err := file.Truncate(0); err != nil {
		t.Fatal(err)
	}
}

func TestMmapFileSize(t *testing.T) {
	file, err := os.Create(t.TempDir() + "/file")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	b, err := Open(Fd(file), 0, 2, READ|WRITE)
	if err != nil {
		t.Fatal(err)
	}
	if err := Munmap(b); err != nil {
		t.Fatal(err)
	}
	if size := Fsize(file); size != 2 {
		t.Fatalf("file size after aligned mapping = %d, want 2", size)
	}
	if b, err := Open(Fd(file), 1, 2, READ|WRITE); err == nil {
		Munmap(b)
		t.Fatal("Open succeeded with an unaligned offset")
	} else if err != syscall.EINVAL {
		t.Errorf("Open with an unaligned offset returned %v, want EINVAL", err)
	}
	if size := Fsize(file); size != 2 {
		t.Errorf("file size after Open rejected an unaligned offset = %d, want 2", size)
	}
	const granularity = 64 * 1024
	if b, err := Open(Fd(file), -granularity, granularity+3, READ|WRITE); err == nil {
		Munmap(b)
		t.Fatal("Open succeeded with a negative offset")
	} else if err != syscall.EINVAL {
		t.Errorf("Open with a negative offset returned %v, want EINVAL", err)
	}
	if size := Fsize(file); size != 2 {
		t.Errorf("file size after Open rejected a negative offset = %d, want 2", size)
	}
}
