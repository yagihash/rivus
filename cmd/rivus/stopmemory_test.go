package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os/exec"
	"strings"
	"testing"
)

func TestSoftLimitFor(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		stop           int64
		max, env, want string
	}{
		{0, "", "", ""},
		{1000, "", "", "800"},
		{1000, "2GiB", "", "2GiB"},
		{1000, "", "1GiB", ""},
	} {
		if got := softLimitFor(c.stop, c.max, c.env); got != c.want {
			t.Errorf("softLimitFor(%d, %q, %q) = %q, want %q", c.stop, c.max, c.env, got, c.want)
		}
	}
}

func TestMemoryStopCheck(t *testing.T) {
	t.Parallel()
	s := &memoryStop{Bytes: 1000}
	s.check(949)
	if s.Flag.Load() {
		t.Fatal("set below 95%")
	}
	s.check(950)
	if !s.Flag.Load() {
		t.Fatal("not set at 95%")
	}
	s.check(1)
	if !s.Flag.Load() {
		t.Fatal("the flag was cleared")
	}
	var none *memoryStop
	none.check(1 << 40) // no -stop-memory: nothing happens
}

type stopRun struct {
	code     int
	stderr   string
	reasons  []string
	stopped  bool
	incomple bool
	findings int
}

func analyzeStop(t *testing.T, dir string, args ...string) stopRun {
	t.Helper()
	cmd := exec.Command(binary, append([]string{"analyze", "-workers", "1", "-rules", "rules.yaml", "-rules", "rules.rules.yaml"}, append(args, "./...")...)...)
	cmd.Stdin = noInput()
	cmd.Dir = dir
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	r := stopRun{}
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatalf("analyze %v: %v", args, err)
		}
		r.code = ee.ExitCode()
	}
	var rep struct {
		Findings []json.RawMessage `json:"findings"`
		Summary  struct {
			Incomplete bool     `json:"incomplete"`
			Reasons    []string `json:"incomplete_reasons"`
		} `json:"summary"`
		Stats struct {
			MemoryStopped bool `json:"memory_stopped"`
		} `json:"stats"`
	}
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("analyze %v: output is not JSON: %v\n%s", args, err, errb.String())
	}
	r.stderr, r.reasons, r.stopped, r.incomple, r.findings = errb.String(), rep.Summary.Reasons, rep.Stats.MemoryStopped, rep.Summary.Incomplete, len(rep.Findings)
	return r
}

// -stop-memory stops the run with the output written, the reason and the exit code of an incomplete run; without it (or at a limit the run
// does not near) the run is as before.
func TestStopMemory(t *testing.T) {
	t.Parallel()
	dir := genTarget(t)
	base := analyzeStop(t, dir)
	if base.code != 0 || base.stopped || base.incomple || len(base.reasons) != 0 {
		t.Fatalf("without the flag: %+v", base)
	}
	far := analyzeStop(t, dir, "-stop-memory", "64GiB")
	if far.code != 0 || far.stopped || far.findings != base.findings {
		t.Errorf("-stop-memory 64GiB changed the run: %+v, without it %+v", far, base)
	}
	off := analyzeStop(t, dir, "-stop-memory", "off")
	if off.code != 0 || off.stopped || off.findings != base.findings {
		t.Errorf("-stop-memory off changed the run: %+v", off)
	}
	near := analyzeStop(t, dir, "-stop-memory", "1MiB")
	if near.code != exitIncomplete || !near.stopped || !near.incomple {
		t.Fatalf("-stop-memory 1MiB: %+v", near)
	}
	found := false
	for _, r := range near.reasons {
		found = found || r == "memory"
		if r == "not_converged" || r == "timeout" {
			t.Errorf("reason %q for a run stopped by memory", r)
		}
	}
	if !found {
		t.Errorf("incomplete_reasons %v has no memory", near.reasons)
	}
	if !strings.Contains(near.stderr, "stopped by -stop-memory") {
		t.Errorf("stderr does not say why the run stopped:\n%s", near.stderr)
	}
}

func TestStopMemoryBadValue(t *testing.T) {
	t.Parallel()
	cmd := exec.Command(binary, "analyze", "-stop-memory", "lots", "./...")
	cmd.Stdin = noInput()
	err := cmd.Run()
	var ee *exec.ExitError
	if !errors.As(err, &ee) || ee.ExitCode() != exitUsage {
		t.Fatalf("a bad size: %v", err)
	}
}
