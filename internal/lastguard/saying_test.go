//go:build darwin || linux

package lastguard

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const sayingEnv = "LASTGUARD_TEST_SAYING"

// lookingStderr is a standard error that adds to each line whether the file that the run had half-made is still there.
type lookingStderr struct{ half string }

func (l lookingStderr) Write(p []byte) (int, error) {
	_, err := os.Stat(l.half)
	fmt.Fprintf(os.Stderr, "there=%v %s", err == nil, p)
	return len(p), nil
}

// stuckStderr is a standard error that nothing reads.
type stuckStderr struct{}

func (stuckStderr) Write([]byte) (int, error) { select {} }

// TestSayingHelper is the run that the tests below start: it has a half-made file, writes half a result and stops moving.
func TestSayingHelper(t *testing.T) {
	how := os.Getenv(sayingEnv)
	if how == "" {
		t.Skip("run by the tests of what the guard says")
	}
	half := os.Getenv(helperEnv)
	if err := os.WriteFile(half, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	var stderr io.Writer = os.Stderr
	switch how {
	case "looking":
		stderr = lookingStderr{half}
	case "stuck":
		stderr = stuckStderr{}
	}
	Arm(Config{Timeout: time.Millisecond, Code: 4, Stderr: stderr, Outside: 200 * time.Millisecond})
	RemoveOnEnd(half)
	if _, err := io.WriteString(Output(os.Stdout), `{"findings": [`); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Minute)
}

func startSaying(how, half string) *exec.Cmd {
	cmd := exec.Command(os.Args[0], "-test.run=^TestSayingHelper$")
	cmd.Env = append(os.Environ(), sayingEnv+"="+how, helperEnv+"="+half)
	return cmd
}

func checkCode(t *testing.T, err error) {
	t.Helper()
	var ee *exec.ExitError
	if !errors.As(err, &ee) || ee.ExitCode() != 4 {
		t.Fatalf("%v, want exit status 4", err)
	}
}

// The line is said before the clean-up, which can take longer than the guard has.
func TestTheLineIsSaidBeforeTheCleanUp(t *testing.T) {
	t.Parallel()
	said, err := startSaying("looking", filepath.Join(t.TempDir(), "half")).CombinedOutput()
	checkCode(t, err)
	if !strings.Contains(string(said), "there=true rivus: stopped by the last guard: ") {
		t.Errorf("the line was not said before the clean-up:\n%s", said)
	}
}

// A standard error that nothing reads does not keep the clean-up.
func TestAStuckStderrDoesNotKeepTheCleanUp(t *testing.T) {
	t.Parallel()
	half := filepath.Join(t.TempDir(), "half")
	checkCode(t, startSaying("stuck", half).Run())
	if _, err := os.Stat(half); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the half-made file is left: %v", err)
	}
}

// With the output and the standard error on one file (> out 2>&1), the line follows what was there: no hole of NUL bytes
// is left where the half result was cut.
func TestTheLineFollowsTheCut(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	out, err := os.Create(filepath.Join(dir, "out"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	cmd := startSaying("same", filepath.Join(dir, "half"))
	cmd.Stdout, cmd.Stderr = out, out
	checkCode(t, cmd.Run())
	got, err := os.ReadFile(out.Name())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(got), "rivus: stopped by the last guard: ") {
		t.Errorf("output = %q, want the line at its start", got)
	}
}
