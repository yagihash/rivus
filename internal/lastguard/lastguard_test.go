package lastguard

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const helperEnv = "LASTGUARD_TEST_DIR"

// TestHelper is the run that the test below starts: it writes half a result and then stops moving.
func TestHelper(t *testing.T) {
	dir := os.Getenv(helperEnv)
	if dir == "" {
		t.Skip("run by TestAHalfWrittenResultIsTakenOut")
	}
	out, err := os.OpenFile(filepath.Join(dir, "out"), os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	half := filepath.Join(dir, "half")
	if err := os.WriteFile(half, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	Arm(Config{Timeout: time.Millisecond, Code: 4, Stderr: os.Stderr, Outside: 200 * time.Millisecond})
	RemoveOnEnd(half)
	// a directory in which a build took the write right away, and the temporary files of a write, beside that of another run
	locked := filepath.Join(dir, "work", "locked")
	if err := os.MkdirAll(locked, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{filepath.Join(locked, "f"), filepath.Join(dir, "graph.tmp-1"),
		filepath.Join(dir, "graph.tmp-1-journal"), filepath.Join(dir, "graph.tmp-12"), filepath.Join(dir, "graph")} {
		if err := os.WriteFile(f, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(locked, 0o500); err != nil {
		t.Fatal(err)
	}
	RemoveOnEnd(filepath.Join(dir, "work"))
	RemoveOnEnd(filepath.Join(dir, "graph.tmp-1"))
	RemoveOnEnd(filepath.Join(dir, "graph.tmp-1-journal"))
	Stage("report: write")
	if _, err := io.WriteString(Output(out), `{"findings": [`); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Minute)
}

// A run that is ended while it writes leaves the output file as it was, and none of the files it had half-made.
func TestAHalfWrittenResultIsTakenOut(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "out"), []byte("before\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestHelper$")
	cmd.Env = append(os.Environ(), helperEnv+"="+dir)
	said, err := cmd.CombinedOutput()
	var ee *exec.ExitError
	if !errors.As(err, &ee) || ee.ExitCode() != 4 {
		t.Fatalf("%v, want exit status 4\n%s", err, said)
	}
	if !strings.Contains(string(said), `at the stage "report: write"`) {
		t.Errorf("the stage is not said:\n%s", said)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "out")); err != nil || string(got) != "before\n" {
		t.Errorf("output = %q (%v), want what it was", got, err)
	}
	for _, name := range []string{"half", "work", "graph.tmp-1", "graph.tmp-1-journal"} {
		if _, err := os.Stat(filepath.Join(dir, name)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s is left: %v", name, err)
		}
	}
	for _, name := range []string{"graph", "graph.tmp-12"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("a file beside the temporary ones: %v", err)
		}
	}
}

// A run with no limit is not watched: nothing of it is wrapped or changed.
func TestNoLimitIsNotWatched(t *testing.T) {
	disarm := Arm(Config{Code: 4, Stderr: io.Discard})
	defer disarm()
	f, err := os.Create(filepath.Join(t.TempDir(), "out"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if w := Output(f); w != io.Writer(f) {
		t.Errorf("Output = %T, want the file itself", w)
	}
}
