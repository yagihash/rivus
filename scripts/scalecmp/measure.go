package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

// Run is one measurement: a shape at one size.
type Run struct {
	N    int              `json:"n"`
	Work map[string]int64 `json:"work"` // counts that depend on the input only (-workers is fixed)
	// Recorded only, never gated: they depend on the machine.
	DurationMS      int64 `json:"duration_ms"`       // stats.duration_ms of rivus
	WallMS          int64 `json:"wall_ms"`           // the process, seen from outside
	PeakMemoryBytes int64 `json:"peak_memory_bytes"` // summary.memory_peak_bytes of rivus
	// stats.extractor_ms and stats.read_ms: the time of the extractor processes and of rivus decoding the stream, without the time it waited for the extractor (Dart and Rust only; they overlap with the IR on disk).
	ExtractorMS *int64 `json:"extractor_ms,omitempty"`
	ReadMS      *int64 `json:"read_ms,omitempty"`
	// Of the shapes of Dart and Rust only (the wall time of the command; see graph.go): rivus index, rivus graph callers, rivus graph path.
	// Pointers: nil is "not a run that pulls a graph" (the fields are left out); 0 is a measured 0 ms and stays in the JSON.
	IndexMS   *int64 `json:"index_ms,omitempty"`
	CallersMS *int64 `json:"graph_callers_ms,omitempty"`
	PathMS    *int64 `json:"graph_path_ms,omitempty"`
}

// rivusArgs: -workers is fixed, because some counts depend on it; -no-deps and -lang go keep the
// input to what goscalegen wrote.
var rivusArgs = []string{"analyze", "-workers", "1", "-no-deps", "-lang", "go", "-detail", "summary", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./..."}

// parseOutput takes the counts out of the JSON that rivus wrote. A count that is missing is an error:
// a gate must not pass over what it could not read.
func parseOutput(out io.Reader, metrics []string) (Run, error) {
	rawStats, summary, err := readOutput(out)
	if err != nil {
		return Run{}, fmt.Errorf("the output of rivus is not JSON: %w", err)
	}
	var stats map[string]json.RawMessage
	if rawStats != nil {
		if err := json.Unmarshal(rawStats, &stats); err != nil {
			return Run{}, fmt.Errorf("the output of rivus is not JSON: %w", err)
		}
	}
	if stats == nil {
		return Run{}, fmt.Errorf("the output of rivus has no stats")
	}
	// A limit of the clock makes the counts depend on the load of the machine: the shape at this size is not measured.
	// load_dependent is missing from an older rivus: the counts say the same.
	var lim struct {
		LoadDependent bool `json:"load_dependent"`
		FuncTimeouts  int  `json:"func_timeouts"`
		RunTimeouts   int  `json:"run_timeouts"`
		TimedOut      bool `json:"timed_out"`
	}
	_ = json.Unmarshal(rawStats, &lim)
	if lim.LoadDependent || lim.FuncTimeouts > 0 || lim.RunTimeouts > 0 || lim.TimedOut {
		return Run{}, fmt.Errorf("a limit of the clock was reached (load_dependent=%v, func_timeouts=%d, run_timeouts=%d, timed_out=%v): the counts depend on the load of the machine, so this is not measured", lim.LoadDependent, lim.FuncTimeouts, lim.RunTimeouts, lim.TimedOut)
	}
	r := Run{Work: map[string]int64{}, PeakMemoryBytes: summary.Peak}
	for _, m := range metrics {
		raw, ok := stats[m]
		if !ok {
			return Run{}, fmt.Errorf("stats.%s is not in the output of rivus", m)
		}
		var v int64
		if err := json.Unmarshal(raw, &v); err != nil {
			return Run{}, fmt.Errorf("stats.%s is not a whole number: %s", m, raw)
		}
		r.Work[m] = v
	}
	if raw, ok := stats["duration_ms"]; ok {
		_ = json.Unmarshal(raw, &r.DurationMS)
	}
	for key, dst := range map[string]**int64{"extractor_ms": &r.ExtractorMS, "read_ms": &r.ReadMS} {
		if raw, ok := stats[key]; ok {
			var v int64
			if json.Unmarshal(raw, &v) == nil {
				*dst = &v
			}
		}
	}
	return r, nil
}

func command(ctx context.Context, dir, name string, args ...string) ([]byte, error) {
	var out bytes.Buffer
	if err := commandTo(ctx, &out, dir, nil, name, args...); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// commandTo is command with the standard output written to stdout (a file, for an output that is not to be held in the memory), and env added
// to the environment.
func commandTo(ctx context.Context, stdout io.Writer, dir string, env []string, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	var errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = stdout, &errb
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %s: %s: %w\n%s", name, strings.Join(args, " "), exitKind(err, errb.String()), err, strings.TrimSpace(tail(errb.String(), 2000)))
	}
	return nil
}

// exitKind says how a command ended, so that a heavy run that was stopped by rivus (-stop-memory: the findings and the reason are written, exit 4)
// is told from one that was killed (a signal: the out-of-memory killer, the runner) and from one that failed.
func exitKind(err error, stderr string) string {
	var ee *exec.ExitError
	if !errors.As(err, &ee) {
		return "failed to run"
	}
	if ws, ok := ee.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
		return fmt.Sprintf("KILLED by signal %d (%v): rivus did not stop itself, so no result was written; on a runner this is usually the out-of-memory killer", int(ws.Signal()), ws.Signal())
	}
	if ee.ExitCode() == 4 && strings.Contains(stderr, "stopped by -stop-memory") {
		return "STOPPED by -stop-memory: rivus stopped itself near the memory limit and wrote what it had; this is a limit that was reached, not a crash"
	}
	return fmt.Sprintf("exited with code %d", ee.ExitCode())
}

func tail(s string, n int) string {
	if len(s) > n {
		return "..." + s[len(s)-n:]
	}
	return s
}

// measure writes the input of the shape at size n under work (MkdirTemp: its path is not the same twice) and runs rivus on it.
func measure(ctx context.Context, t *tools, rivus, work string, s *Shape, n int) (Run, error) {
	dir, err := os.MkdirTemp(work, fmt.Sprintf("%s-%d-", s.Name, n))
	if err != nil {
		return Run{}, err
	}
	defer os.RemoveAll(dir)
	if err := t.generate(ctx, s, dir, n); err != nil {
		return Run{}, err
	}
	out, err := os.CreateTemp(work, "out-*.json")
	if err != nil {
		return Run{}, err
	}
	defer os.Remove(out.Name())
	defer out.Close()
	t0 := time.Now()
	runDir, env := s.place(dir)
	err = commandTo(ctx, out, runDir, env, rivus, withStopMemory(s.rivusArgs(), os.Getenv("SCALECMP_STOP_MEMORY"))...)
	wall := time.Since(t0)
	if err != nil {
		return Run{}, fmt.Errorf("rivus: %w", err)
	}
	if _, err := out.Seek(0, io.SeekStart); err != nil {
		return Run{}, err
	}
	r, err := parseOutput(out, s.metrics())
	if err != nil {
		return Run{}, err
	}
	if _, err := out.Seek(0, io.SeekStart); err != nil {
		return Run{}, err
	}
	if err := s.verify(out); err != nil {
		return Run{}, fmt.Errorf("%s %s=%d: %w", s.Name, s.Param, n, err)
	}
	r.N, r.WallMS = n, wall.Milliseconds()
	if (s.Lang == "dart" || s.Lang == "rust") && !s.noGraph && s.dependency() != depPubCache {
		if err := graphTimes(ctx, rivus, dir, s.Lang, &r); err != nil {
			return Run{}, err
		}
	}
	return r, nil
}

// withStopMemory puts -stop-memory <size> after the command name of args (size "": args as they are), so that a run that nears the memory
// of the runner stops and says so (see exitKind) and is not killed. SCALECMP_STOP_MEMORY gives the size; without it the runs are as before.
func withStopMemory(args []string, size string) []string {
	if size == "" || len(args) == 0 {
		return args
	}
	out := append([]string{args[0], "-stop-memory", size}, args[1:]...)
	return out
}
