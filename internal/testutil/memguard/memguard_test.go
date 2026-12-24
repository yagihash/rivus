package memguard

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

const childEnv = "MEMGUARD_TEST_CHILD"

func TestMain(m *testing.M) {
	Start()
	os.Exit(m.Run())
}

// TestChildAllocates is what the child of TestOverTheLimit runs: it grows until the guard stops it.
func TestChildAllocates(t *testing.T) {
	if os.Getenv(childEnv) == "" {
		t.Skip("only in the child process of TestOverTheLimit")
	}
	var held [][]byte
	// bounded, so that a guard that does not work fails the test and does not take the machine
	for range 1024 {
		b := make([]byte, 1<<20)
		for i := 0; i < len(b); i += 4096 {
			b[i] = 1
		}
		held = append(held, b)
	}
	time.Sleep(10 * interval)
	t.Fatalf("held %d MiB and was not stopped", len(held))
}

func child(t *testing.T, limit string) (int, string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestChildAllocates$")
	cmd.Env = append(os.Environ(), childEnv+"=1", Env+"="+limit)
	out, err := cmd.CombinedOutput()
	var ee *exec.ExitError
	if !errors.As(err, &ee) {
		t.Fatalf("the child did not fail: %v\n%s", err, out)
	}
	return ee.ExitCode(), string(out)
}

func TestOverTheLimit(t *testing.T) {
	code, out := child(t, "128MiB")
	if code != ExitCode {
		t.Errorf("exit code %d, want %d\n%s", code, ExitCode, out)
	}
	for _, want := range []string{"over the limit of 128 MiB", "running tests: TestChildAllocates;", "goroutine "} {
		if !strings.Contains(out, want) {
			t.Errorf("the output has no %q:\n%s", want, out)
		}
	}
}

// A limit that cannot be read stops the run: the default in its place would not be what was asked for.
func TestUnreadableLimit(t *testing.T) {
	code, out := child(t, "6GB")
	if code != ExitCode || !strings.Contains(out, `"6GB" is not a size`) {
		t.Errorf("exit code %d\n%s", code, out)
	}
}

func BenchmarkCheck(b *testing.B) {
	for b.Loop() {
		check(^uint64(0))
	}
}
