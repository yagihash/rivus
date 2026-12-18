package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
)

// The tests of testdata/rust-flow read the same extraction, so the extractor runs once for the run of the tests. Every test only
// reads the directory and the stream (a test that changes the stream copies it first), and writes its own IR file.
var rustFlowShared struct {
	once   sync.Once
	dir    string
	stream []byte
	err    error
}

// rustFlowIR returns the directory of testdata/rust-flow and the IR that the Rust extractor wrote for it. The stream is shared:
// do not change it.
func rustFlowIR(t *testing.T) (dir string, stream []byte) {
	t.Helper()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	s := &rustFlowShared
	s.once.Do(func() {
		var abs string
		if abs, s.err = filepath.Abs(bin); s.err != nil {
			return
		}
		if s.dir, s.err = filepath.Abs(filepath.Join("..", "..", "testdata", "rust-flow")); s.err != nil {
			return
		}
		s.stream, s.err = exec.Command(abs, s.dir).Output()
	})
	if s.err != nil {
		t.Fatalf("the extractor failed: %v", s.err)
	}
	return s.dir, s.stream
}
