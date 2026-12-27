package main

import (
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
	"time"
)

// A step before the analysis that never ends and never looks at the limit does not keep the run going.
func TestStopMemoryDoesNotWaitForAStalledStep(t *testing.T) {
	t.Parallel()
	dir := genTarget(t)
	for _, stage := range []string{stageExtract, stageLoad} {
		for _, c := range [][]string{
			{"analyze"},
			{"query", "-source", "net/http.Request.FormValue"},
			{"index"},
			{"models", "coverage"},
		} {
			args := append(c, "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-stop-memory", "64GiB", "./...")
			if c[0] == "index" {
				args = append([]string{"index", "-db", filepath.Join(t.TempDir(), "graph.db")}, args[1:]...)
			}
			start := time.Now()
			r := runStalled(t, dir, stage, args...)
			if r.code != exitIncomplete || !strings.Contains(r.stderr, "at the "+stage+" stage") {
				t.Errorf("%v stalled at %s: exit %d\n%s", c, stage, r.code, r.stderr)
			}
			if c[0] == "analyze" {
				checkStopped(t, r, stage)
				if len(r.rep.Findings) != 0 {
					t.Errorf("%s: %d findings before the analysis", stage, len(r.rep.Findings))
				}
			}
			// loose: the machine may be busy; without the watch the run never ends
			if d := time.Since(start); d > time.Minute {
				t.Errorf("%v stalled at %s: ended after %v", c, stage, d)
			}
		}
	}
}

// runStalled is a run whose work stops for good in a step of that stage, where the limit is reached too (a limit reached
// before would end the run ahead of the step); a run that does not end is killed.
func runStalled(t *testing.T, dir, stage string, args ...string) stageRun {
	t.Helper()
	return runEnv(t, dir, []string{stallStageEnv + "=" + stage}, 2*time.Minute, args...)
}

func TestAwait(t *testing.T) {
	t.Parallel()
	s := newMemoryStop(1000)
	defer s.cancel()
	want := exec.ErrNotFound
	if err := s.await(func() error { return want }); err != want {
		t.Errorf("await = %v, want the error of the work", err)
	}
	s.check(1000)
	// work that ends by itself within the grace is waited for
	ended := false
	if err := s.await(func() error { ended = true; return nil }); err != nil || !ended {
		t.Errorf("await = %v, ended %v", err, ended)
	}
	never := make(chan struct{})
	defer close(never)
	defer func() {
		if n, ok := recover().(stopNow); !ok || n.s != s {
			t.Errorf("want the panic of checkpoint, got %v", n)
		}
	}()
	_ = s.await(func() error { <-never; return nil })
	t.Error("await returned")
}

// Once the limit is reached the soft limit of the runtime is taken off.
func TestStopMemoryReleasesTheSoftLimit(t *testing.T) {
	// not parallel: the soft limit is of the process
	if os.Getenv(stopStageEnv) != "" {
		t.Skip("the stage is set from outside")
	}
	const soft = 1 << 40
	before := debug.SetMemoryLimit(soft)
	defer debug.SetMemoryLimit(before)
	s := newMemoryStop(1000)
	defer s.cancel()
	defer s.releaseSoftLimit()()
	if got := debug.SetMemoryLimit(-1); got != soft {
		t.Fatalf("soft limit %d before the limit is reached", got)
	}
	s.check(1000)
	for start := time.Now(); debug.SetMemoryLimit(-1) != math.MaxInt64; time.Sleep(time.Millisecond) {
		if time.Since(start) > 30*time.Second {
			t.Fatal("the soft limit was not taken off")
		}
	}
}

// The end of the watch waits for a release that has begun: a batch sets the soft limit of the next job right after it, which
// a late release would take off.
func TestStopMemorySoftLimitReleaseEndsWithTheWatch(t *testing.T) {
	// not parallel: the soft limit is of the process
	const soft = 1 << 40
	before := debug.SetMemoryLimit(soft)
	defer debug.SetMemoryLimit(before)
	for i := range 100 {
		s := newMemoryStop(1000)
		end := s.releaseSoftLimit()
		s.check(1000)
		end()
		if got := debug.SetMemoryLimit(soft); got != math.MaxInt64 {
			t.Fatalf("run %d: the watch ended before the release it had begun (soft limit %d)", i, got)
		}
	}
}
