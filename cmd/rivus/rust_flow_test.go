package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// testdata/rust-flow holds, a module for each syntax of Rust whose flow of values the extractor has to write out (`?`, `+=`, a slice of an array, a thread, `&&` and `||`, ...), the flows and the
// controls with annotations, and the run with -numeric-taint (the values are numbers) must find exactly what they say.
func TestRustFlowSyntaxes(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "rust-flow"))
	if err != nil {
		t.Fatal(err)
	}
	stream, err := exec.Command(bin, dir).Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	c := checkCuratedIROpts(t, dir, stream, ".rs", annotOpts{extraArgs: []string{"-numeric-taint"}})
	if c.detect != 44 || c.quiet != 25 || c.missSilent != 1 || c.missTrace != 2 || c.fp != 2 {
		t.Errorf("want 44 flows to find, one silent miss (held-ref in elem_field.rs), two misses with an unsupported_construct trace (a union, an asm in unmodeled.rs), 25 sinks to keep quiet and two sinks that are reported wrongly (rec_path.rs, thread.rs), got %+v", c)
	}
}
