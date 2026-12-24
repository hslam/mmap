//go:build !darwin && !linux && !windows && !dragonfly && !freebsd && !netbsd && !openbsd
// +build !darwin,!linux,!windows,!dragonfly,!freebsd,!netbsd,!openbsd

package mmap

import (
	"io"
	"io/ioutil"
	"math"
	"os"
	"syscall"
	"testing"
)

func testFile(t *testing.T, name, data string) *os.File {
	t.Helper()
	file, err := os.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { file.Close() })
	if _, err := file.Write([]byte(data)); err != nil {
		t.Fatal(err)
	}
	return file
}

func checkFile(t *testing.T, name, want string) {
	t.Helper()
	data, err := ioutil.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != want {
		t.Fatalf("%s contains %q, want %q", name, data, want)
	}
}

func TestMmapPastEOF(t *testing.T) {
	file := testFile(t, t.TempDir()+"/file", "abcd")
	if b, err := Open(Fd(file), 0, math.MaxInt, READ); err == nil {
		Munmap(b)
		t.Fatal("Open succeeded with a length larger than the file")
	} else if err != errPastEOF {
		t.Fatalf("Open with length MaxInt returned %v, want %v", err, errPastEOF)
	}
	if b, err := Open(Fd(file), 2, 3, READ); err == nil {
		Munmap(b)
		t.Fatal("Open succeeded past the end of the file")
	} else if err != errPastEOF {
		t.Fatalf("Open at offset 2 with length 3 returned %v, want %v", err, errPastEOF)
	}
	if _, err := Open(Fd(file), math.MaxInt64, 2, READ); err != syscall.EINVAL {
		t.Fatalf("Open with an overflowing range returned %v, want EINVAL", err)
	}
}

func TestMmapReadOnlyFile(t *testing.T) {
	name := t.TempDir() + "/file"
	testFile(t, name, "a")
	file, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	if b, err := Open(Fd(file), 0, 1, READ|WRITE); err == nil {
		Munmap(b)
		t.Fatal("Open allowed a shared writable mapping of a read-only file")
	} else if err != syscall.EACCES {
		t.Fatalf("Open returned %v, want EACCES", err)
	}
	for _, p := range []Prot{READ, READ | WRITE | COPY} {
		b, err := Open(Fd(file), 0, 1, p)
		if err != nil {
			t.Fatal(err)
		}
		if p&COPY != 0 {
			b[0] = 'b'
		}
		if err := Munmap(b); err != nil {
			t.Fatal(err)
		}
	}
	checkFile(t, name, "a")
}

func TestWriteback(t *testing.T) {
	for _, test := range []struct {
		name            string
		prot            Prot
		syncBeforeUnmap bool
		want            string
	}{
		{"shared", READ | WRITE, false, "edit"},
		{"shared after Msync", READ | WRITE, true, "edit"},
		{"read", READ, true, "next"},
		{"copy", READ | WRITE | COPY, true, "tail"},
	} {
		t.Run(test.name, func(t *testing.T) {
			file := testFile(t, t.TempDir()+"/file", "headtail")
			if _, err := file.Seek(1, io.SeekStart); err != nil {
				t.Fatal(err)
			}
			b, err := Open(Fd(file), 4, 4, test.prot)
			if err != nil {
				t.Fatal(err)
			}
			if string(b) != "tail" {
				t.Fatalf("mapped %q, want tail", b)
			}
			if test.prot&WRITE != 0 {
				copy(b, "edit")
			} else if _, err := file.WriteAt([]byte("next"), 4); err != nil {
				t.Fatal(err)
			}
			if test.syncBeforeUnmap {
				if err := Msync(b); err != nil {
					t.Fatal(err)
				}
				checkFile(t, file.Name(), "head"+test.want)
			}
			if err := Munmap(b); err != nil {
				t.Fatal(err)
			}
			if pos, err := file.Seek(0, io.SeekCurrent); err != nil {
				t.Fatal(err)
			} else if pos != 1 {
				t.Fatalf("file position = %d, want 1", pos)
			}
			checkFile(t, file.Name(), "head"+test.want)
		})
	}
}

func TestOverlappingMappings(t *testing.T) {
	file := testFile(t, t.TempDir()+"/file", "abcd")
	a, err := Open(Fd(file), 0, 4, READ|WRITE)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Open(Fd(file), 0, 4, READ|WRITE)
	if err != nil {
		t.Fatal(err)
	}
	a[1], a[2] = 'B', 'C'
	if err := Msync(a); err != nil {
		t.Fatal(err)
	}
	b[0], b[2] = 'A', 'X'
	a[3] = 'D'
	if err := Munmap(b); err != nil {
		t.Fatal(err)
	}
	if err := Munmap(a); err != nil {
		t.Fatal(err)
	}
	checkFile(t, file.Name(), "ABXD")
}
