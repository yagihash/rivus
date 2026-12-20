package iopipe

import (
	"io"

	"example.com/cases/lib"
)

// The two ends of an io.Pipe are one pipe: what the writer is given is what the reader reads.

func Read() {
	r, w := io.Pipe()
	go func() {
		_, _ = w.Write([]byte(lib.Source())) // @source(pipe_read)
		_ = w.Close()
	}()
	buf := make([]byte, 64)
	n, _ := r.Read(buf)
	lib.Sink(string(buf[:n])) // @sink(pipe_read)
}

func ReadAll() {
	r, w := io.Pipe()
	go func() {
		_, _ = w.Write([]byte(lib.Source())) // @source(pipe_readall)
		_ = w.Close()
	}()
	b, _ := io.ReadAll(r)
	lib.Sink(string(b)) // @sink(pipe_readall)
}

// no finding: the reader of another pipe
func Decoy() {
	_, w := io.Pipe()
	r2, _ := io.Pipe()
	go func() { _, _ = w.Write([]byte(lib.Source())) }()
	buf := make([]byte, 64)
	n, _ := r2.Read(buf)
	lib.Sink(string(buf[:n])) // @sink(none)
}

// no finding: nothing tainted is written
func Clean() {
	r, w := io.Pipe()
	go func() { _, _ = w.Write([]byte("const")); _ = w.Close() }()
	buf := make([]byte, 64)
	n, _ := r.Read(buf)
	lib.Sink(string(buf[:n])) // @sink(none)
}
