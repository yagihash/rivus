package main

import (
	"bytes"
	"errors"
	"os/exec"
	"strings"
	"testing"
)

// wantFailure runs cmd and checks how it failed: its exit code, and a part of what it wrote to the standard error. It returns the
// standard error. A check of "did not exit with 0" alone passes for a crash, for an error of another cause and for a silent one.
func wantFailure(t *testing.T, cmd *exec.Cmd, code int, stderrHas string) string {
	t.Helper()
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()
	var ee *exec.ExitError
	if !errors.As(err, &ee) || ee.ExitCode() != code {
		t.Errorf("rivus %v: %v, want exit code %d\n%s", cmd.Args[1:], err, code, stderr.String())
	}
	if !strings.Contains(stderr.String(), stderrHas) {
		t.Errorf("rivus %v: the standard error does not say %q:\n%s", cmd.Args[1:], stderrHas, stderr.String())
	}
	return stderr.String()
}
