package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A comparison makes a bool of its operands, and the bool is followed with -numeric-taint: on numbers (a BinaryOp of the
// MIR), on a String and on a type with its own PartialEq (a call of std::cmp::PartialOrd::lt and the like, which
// rust-pure.yaml says flows from the arguments to the result). testdata/rust-numeric holds the flows and the controls with
// annotations, and the run with the flag must find exactly what they say. src/stdlib.rs holds the lengths (they carry the text) and
// str::replace (the text it searches for is not in the result).
func TestRustComparisonFlowWithNumericTaint(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "rust-numeric"))
	if err != nil {
		t.Fatal(err)
	}
	stream, err := exec.Command(bin, dir).Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	c := checkCuratedIROpts(t, dir, stream, ".rs", annotOpts{extraArgs: []string{"-numeric-taint"}})
	if c.detect != 7 || c.quiet != 4 {
		t.Errorf("want seven flows to find and four sinks to keep quiet, got %+v", c)
	}
}
