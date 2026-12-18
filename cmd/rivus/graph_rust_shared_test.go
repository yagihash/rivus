package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// rustBinary is the Rust extractor of RIVUS_RUST as an absolute path; the test is skipped (or fails, with RIVUS_REQUIRE_RUST) without it.
func rustBinary(t *testing.T) string {
	t.Helper()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	return bin
}

// rustGraphCalls extracts the Rust crate in dir, indexes it with a graph and returns what `graph calls` prints for it.
func rustGraphCalls(t *testing.T, bin, dir string) []byte {
	t.Helper()
	stream, err := exec.Command(bin, dir).Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	irFile := filepath.Join(dir, "p.jsonl")
	write(t, irFile, string(stream))
	db := filepath.Join(dir, "g.db")
	runIn(t, binary, dir, nil, "index", "-ir", irFile, "-no-project-rules", "-graph", db)
	return runIn(t, binary, dir, nil, "graph", "calls", "-graph", db)
}
