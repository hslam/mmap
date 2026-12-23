package mmap

import (
	"syscall/js"
	"testing"
)

func TestOpenShortReads(t *testing.T) {
	file := testFile(t, t.TempDir()+"/file", "headtail")
	fd := Fd(file)
	fs := js.Global().Get("fs")
	read := fs.Get("read")
	shortRead := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		if args[0].Int() == fd && args[3].Int() > 1 {
			args[3] = js.ValueOf(1)
		}
		return read.Invoke(args[0], args[1], args[2], args[3], args[4], args[5])
	})
	defer shortRead.Release()
	fs.Set("read", shortRead)
	defer fs.Set("read", read)

	b, err := Open(fd, 4, 4, READ)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "tail" {
		t.Errorf("mapped %q, want tail", b)
	}
	if err := Munmap(b); err != nil {
		t.Fatal(err)
	}
}
