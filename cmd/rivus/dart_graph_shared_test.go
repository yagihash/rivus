package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// The graph tests of the Dart sample (extractor/dart/test/sample) and of testdata/dart/cases read the same extraction, so each
// is made once for the run of the tests. The streams and the graphs are only read.
var dartSampleShared struct {
	once   sync.Once
	stream []byte
	err    error
}

// dartSampleStream returns the IR that the Dart extractor wrote for extractor/dart/test/sample. The stream is shared: do not
// change it.
func dartSampleStream(t *testing.T) []byte {
	t.Helper()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	ensureDartSamplePub(t, dart)
	s := &dartSampleShared
	s.once.Do(func() {
		extractor, _ := filepath.Abs("../../extractor/dart")
		words := strings.Fields(dart)
		cmd := exec.Command(words[0], append(words[1:], "run", "bin/rivus_dart.dart", "test/sample")...)
		cmd.Dir = extractor
		s.stream, s.err = cmd.Output()
	})
	if s.err != nil {
		t.Fatalf("the extractor failed: %v", s.err)
	}
	return s.stream
}
