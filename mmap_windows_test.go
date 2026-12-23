package mmap

import (
	"os"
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
	// An unaligned offset makes MapViewOfFile fail after CreateFileMapping succeeds.
	// Truncate(0) fails on Windows if the mapping handle leaks.
	if b, err := Open(Fd(file), 1, 1, READ); err == nil {
		Munmap(b)
		t.Fatal("Open succeeded with an unaligned offset")
	}
	if err := file.Truncate(0); err != nil {
		t.Fatal(err)
	}
}
