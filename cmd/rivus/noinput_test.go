package main

import (
	"context"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// noInput is the standard input of a rivus that a test starts: an empty one, which is never a terminal and ends at once. A child that
// is given none gets /dev/null, but a test that runs `go test` on a terminal must not depend on that: a question of rivus (`Read the
// Rust project? [Y/n]`) would wait for the person at the terminal until the whole run times out.
func noInput() io.Reader { return strings.NewReader("") }

// A Go project with a Rust project beside it, analysed by the binary as a child process with no input: nothing is asked, the run ends
// by itself, and the Rust project is not built (its build.rs does not run).
func TestAutoRustIsNotAskedWithoutATerminal(t *testing.T) {
	t.Parallel()
	dir, ran := autoProject(t, true)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, "analyze", "-lang", "auto", "./...")
	cmd.Dir = dir
	cmd.Stdin = noInput()
	out, _ := cmd.CombinedOutput() // the exit code is not the point: a skipped Rust project and a run that reads Go both end
	if ctx.Err() != nil {
		t.Fatalf("the run did not end (it is waiting for an answer?):\n%s", out)
	}
	if strings.Contains(string(out), "Read the Rust project?") {
		t.Errorf("rivus asked on an input that is not a terminal:\n%s", out)
	}
	if _, err := os.Stat(ran); err == nil {
		t.Error("the build script of the Rust project ran without an answer")
	}
}
