//go:build unix

package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// smallModule is a Go module that is read in a moment.
func smallModule(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, src := range map[string]string{
		"go.mod":  "module small\n\ngo 1.27\n",
		"main.go": "package main\n\nimport (\n\t\"os\"\n\t\"os/exec\"\n)\n\nfunc main() { _ = exec.Command(os.Args[1]).Run() }\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// runGuarded runs rivus, which is to end on its own however long what it started would run.
func runGuarded(t *testing.T, dir string, env []string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Stdin = noInput()
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	// a process that was left behind keeps the pipes open: the test is to say so, not to wait for it
	cmd.WaitDelay = 5 * time.Second
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatalf("%v: %v\n%s", args, err, errb.String())
		}
		code = ee.ExitCode()
	}
	if ctx.Err() != nil {
		t.Fatalf("%v did not end\n%s", args, errb.String())
	}
	return code, out.String(), errb.String()
}

// checkGuarded checks a run that the last guard ended at stage.
func checkGuarded(t *testing.T, code int, stdout, stderr, limit, stage string) {
	t.Helper()
	if code != exitIncomplete {
		t.Errorf("exit %d, want %d", code, exitIncomplete)
	}
	if stdout != "" {
		t.Errorf("a result was written:\n%s", stdout)
	}
	for _, want := range []string{"stopped by the last guard: ", limit, "at the stage " + strconv.Quote(stage)} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr does not say %q:\n%s", want, stderr)
		}
	}
}

// checkGone checks that the processes end (they are not of this one: the system takes them away).
func checkGone(t *testing.T, pids []string) {
	t.Helper()
	for _, s := range pids {
		pid, err := strconv.Atoi(s)
		if err != nil {
			t.Fatal(err)
		}
		for end := time.Now().Add(10 * time.Second); syscall.Kill(pid, 0) == nil; time.Sleep(50 * time.Millisecond) {
			if time.Now().After(end) {
				t.Errorf("process %d was left running", pid)
				_ = syscall.Kill(pid, syscall.SIGKILL)
				break
			}
		}
	}
}

var testChild = regexp.MustCompile(`rivus: test child (\d+) (\d+)`)

// A step that looks at no limit does not keep a run that has one from ending: the run says the step and exits 4.
func TestLastGuardEndsAStuckStage(t *testing.T) {
	t.Parallel()
	dir := smallModule(t)
	// -timeout is counted from the start of the parts it does not count: the allowance has to hold the reading of the
	// module. -stop-memory counts from its line, which the hook reaches.
	timeout := []string{"-timeout", "1s", "-stop-memory", "off"}
	memory := []string{"-stop-memory", "64GiB"}
	for _, c := range []struct {
		limit, grace, stage, how string
		flags                    []string
	}{
		{"-timeout is 1s", "10s", "analyze: resolve", "sleep", timeout},
		{"-timeout is 1s", "10s", "analyze: taint", "spin", timeout},
		{"-timeout is 1s", "10s", "analyze: findings", "sleep", timeout},
		{"-timeout is 1s", "10s", "report: build findings", "child", timeout},
		{"-stop-memory", "1s", "analyze: resolve", "spin", memory},
		{"-stop-memory", "1s", "report: write", "sleep", memory},
		{"-stop-memory", "1s", "load", "child", memory},
	} {
		t.Run(c.limit+" "+c.stage+" "+c.how, func(t *testing.T) {
			t.Parallel()
			args := append(append([]string{"analyze", "-workers", "1"}, c.flags...), "./...")
			env := []string{guardGraceEnv + "=" + c.grace, guardHangEnv + "=" + c.stage + "=" + c.how}
			code, stdout, stderr := runGuarded(t, dir, env, args...)
			checkGuarded(t, code, stdout, stderr, c.limit, c.stage)
			if c.how != "child" {
				return
			}
			m := testChild.FindStringSubmatch(stderr)
			if m == nil {
				t.Fatalf("no child was started:\n%s", stderr)
			}
			checkGone(t, m[1:])
		})
	}
}

// An extractor that does not end is ended with the run, and no process of it is left.
func TestLastGuardEndsAStuckExtractor(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "pubspec.yaml"), []byte("name: stuck\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	work := t.TempDir()
	fake, pids := filepath.Join(work, "extractor.sh"), filepath.Join(work, "pids")
	// it fails at the question for its version, and at the reading it starts a process and waits for it
	script := "case \"$*\" in *--version*) exit 1;; esac\nsleep 600 &\necho \"$$ $!\" >'" + pids + "'\nwait\n"
	if err := os.WriteFile(fake, []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}
	env := []string{guardGraceEnv + "=10s", "RIVUS_DART_EXTRACTOR=sh " + fake}
	code, stdout, stderr := runGuarded(t, dir, env, "analyze", "-lang", "dart", "-timeout", "1s")
	checkGuarded(t, code, stdout, stderr, "-timeout is 1s", "extract: dart")
	got, err := os.ReadFile(pids)
	if err != nil {
		t.Fatalf("the extractor was not started: %v\n%s", err, stderr)
	}
	checkGone(t, strings.Fields(string(got)))
}

// A run that ends within its limits is what it is without them: the guard says nothing and changes no code. With no
// limit the hook that stops a stage does nothing, as there is nothing to end the run.
func TestLastGuardLeavesARunThatEnds(t *testing.T) {
	t.Parallel()
	dir := smallModule(t)
	env := []string{guardGraceEnv + "=1m"}
	hooked := append([]string{guardHangEnv + "=analyze: resolve=sleep"}, env...)
	code, free, stderr := runGuarded(t, dir, hooked, "analyze", "-workers", "1", "./...")
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr)
	}
	code, limited, stderr := runGuarded(t, dir, env, "analyze", "-workers", "1", "-timeout", "5m", "-stop-memory", "64GiB", "./...")
	if code != 0 || strings.Contains(stderr, "last guard") {
		t.Fatalf("exit %d\n%s", code, stderr)
	}
	// the times and the memory of the two runs differ
	findings := regexp.MustCompile(`(?s)"findings": \[.*?\n  \]`)
	a, b := findings.FindString(free), findings.FindString(limited)
	if a == "" || a != b {
		t.Errorf("findings differ:\n%s\n%s", a, b)
	}
}
