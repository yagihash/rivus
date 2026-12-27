//go:build darwin || linux

package lastguard

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"testing"
	"time"
)

const endingEnv = "LASTGUARD_TEST_ENDING"

// heldStderr is a standard error that holds the guard, which has killed the processes of the run by then and has not
// ended it, until the run has written its result or has had a second to.
type heldStderr struct{ wrote <-chan struct{} }

func (h heldStderr) Write(p []byte) (int, error) {
	select {
	case <-h.wrote:
	case <-time.After(time.Second):
	}
	return os.Stderr.Write(p)
}

// TestEndingHelper is the run that the test below starts: it waits for a process that does not end, and writes its result
// as soon as that wait is over, which is when the guard kills the process.
func TestEndingHelper(t *testing.T) {
	if os.Getenv(endingEnv) == "" {
		t.Skip("run by TestNoResultOnceTheEndHasBegun")
	}
	wrote := make(chan struct{})
	Arm(Config{Timeout: time.Millisecond, Code: 4, Stderr: heldStderr{wrote}, Outside: 200 * time.Millisecond})
	_ = exec.Command("sleep", "600").Run()
	_, _ = io.WriteString(Output(os.Stdout), `{"findings": []}`)
	close(wrote)
	time.Sleep(time.Minute)
}

// A run that the guard wakes up, by killing what it waited for, writes nothing of its result: neither to a pipe nor to a
// file.
func TestNoResultOnceTheEndHasBegun(t *testing.T) {
	for _, to := range []string{"pipe", "file"} {
		t.Run(to, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestEndingHelper$")
			cmd.Env = append(os.Environ(), endingEnv+"=1")
			var piped, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &piped, &stderr
			var file *os.File
			if to == "file" {
				f, err := os.CreateTemp(t.TempDir(), "out")
				if err != nil {
					t.Fatal(err)
				}
				defer f.Close()
				file, cmd.Stdout = f, f
			}
			err := cmd.Run()
			var ee *exec.ExitError
			if !errors.As(err, &ee) || ee.ExitCode() != 4 {
				t.Fatalf("%v, want exit status 4\n%s", err, stderr.String())
			}
			got := piped.Bytes()
			if file != nil {
				if got, err = os.ReadFile(file.Name()); err != nil {
					t.Fatal(err)
				}
			}
			if len(got) != 0 {
				t.Errorf("a result was written to the %s: %s", to, got)
			}
		})
	}
}
