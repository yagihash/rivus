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
// annotations, and the run with the flag must find exactly what they say.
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
	if c.detect != 3 || c.quiet != 2 {
		t.Errorf("want three flows to find and two sinks to keep quiet, got %+v", c)
	}
}
