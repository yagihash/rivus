package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/report"
)

type stageRun struct {
	code   int
	stderr string
	rep    struct {
		Findings []json.RawMessage `json:"findings"`
		Summary  struct {
			MemoryPhases []struct {
				Phase string `json:"phase"`
			} `json:"memory_phases"`
			Incomplete        bool     `json:"incomplete"`
			Reasons           []string `json:"incomplete_reasons"`
			LoadDependent     bool     `json:"load_dependent"`
			LoadDependentNote string   `json:"load_dependent_note"`
		} `json:"summary"`
		Stats struct {
			MemoryStopped bool   `json:"memory_stopped"`
			Stage         string `json:"memory_stopped_stage"`
			LoadDependent bool   `json:"load_dependent"`
		} `json:"stats"`
	}
}

// runStage runs rivus in dir; a stage that is not "" is the one at whose start the limit counts as reached.
func runStage(t *testing.T, dir, stage string, args ...string) stageRun {
	t.Helper()
	return runEnv(t, dir, []string{stopStageEnv + "=" + stage}, 5*time.Minute, args...)
}

// runEnv runs rivus in dir with env added, and kills it after limit.
func runEnv(t *testing.T, dir string, env []string, limit time.Duration, args ...string) stageRun {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Stdin = noInput()
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	r := stageRun{}
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatalf("%v: %v", args, err)
		}
		r.code = ee.ExitCode()
	}
	r.stderr = errb.String()
	if out.Len() > 0 {
		if err := json.Unmarshal(out.Bytes(), &r.rep); err != nil {
			t.Fatalf("%v: output is not JSON: %v\n%s", args, err, r.stderr)
		}
	}
	return r
}

// checkStopped checks what every run that -stop-memory stopped says.
func checkStopped(t *testing.T, r stageRun, stage string) {
	t.Helper()
	s := r.rep.Summary
	if r.code != exitIncomplete || !r.rep.Stats.MemoryStopped || r.rep.Stats.Stage != stage {
		t.Fatalf("exit %d, memory_stopped %v at %q, want the stage %q:\n%s", r.code, r.rep.Stats.MemoryStopped, r.rep.Stats.Stage, stage, r.stderr)
	}
	if !s.Incomplete || len(s.Reasons) == 0 || s.Reasons[0] != "memory" {
		t.Errorf("incomplete %v, reasons %v, want memory", s.Incomplete, s.Reasons)
	}
	if !r.rep.Stats.LoadDependent || !s.LoadDependent || !strings.Contains(s.LoadDependentNote, "-stop-memory") {
		t.Errorf("load_dependent %v / %v, note %q", r.rep.Stats.LoadDependent, s.LoadDependent, s.LoadDependentNote)
	}
	if !strings.Contains(r.stderr, "stopped by -stop-memory") || !strings.Contains(r.stderr, "at the "+stage+" stage") {
		t.Errorf("stderr does not say where the run stopped:\n%s", r.stderr)
	}
}

// Each stage stops the run and is named in the record; before the analysis there are no findings.
func TestStopMemoryStages(t *testing.T) {
	t.Parallel()
	dir := genTarget(t)
	args := []string{"analyze", "-workers", "1", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-stop-memory", "64GiB", "./..."}
	base := runStage(t, dir, "", args...)
	if base.code != 0 || base.rep.Stats.MemoryStopped || base.rep.Stats.Stage != "" || len(base.rep.Findings) == 0 {
		t.Fatalf("not at the limit: exit %d, %+v\n%s", base.code, base.rep.Stats, base.stderr)
	}
	// a run under a limit has the same phases and findings as one without
	free := runStage(t, dir, "", "analyze", "-workers", "1", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./...")
	if len(free.rep.Summary.MemoryPhases) == 0 || !slices.Equal(base.rep.Summary.MemoryPhases, free.rep.Summary.MemoryPhases) || len(base.rep.Findings) != len(free.rep.Findings) {
		t.Errorf("phases %v and %d findings under a limit, %v and %d without", base.rep.Summary.MemoryPhases, len(base.rep.Findings), free.rep.Summary.MemoryPhases, len(free.rep.Findings))
	}
	for _, stage := range []string{stageExtract, stageLoad, stageTaint} {
		r := runStage(t, dir, stage, args...)
		checkStopped(t, r, stage)
		if stage != stageTaint && (len(r.rep.Findings) != 0 || !strings.Contains(r.stderr, "no findings")) {
			t.Errorf("%s: %d findings before the analysis:\n%s", stage, len(r.rep.Findings), r.stderr)
		}
	}
}

// A command that writes a database file and is stopped before the graph is made says that it was not written.
func TestStopMemoryWritesNoDatabase(t *testing.T) {
	t.Parallel()
	dir := genTarget(t)
	for _, c := range [][]string{
		{"index", "-stop-memory", "64GiB"},
		{"index", "-flow", "-stop-memory", "64GiB"},
		{"analyze", "-stop-memory", "64GiB"},
	} {
		db := filepath.Join(t.TempDir(), "graph.db")
		r := runStage(t, dir, stageLoad, append(c, "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-db", db, "./...")...)
		if r.code != exitIncomplete || !strings.Contains(r.stderr, "at the load stage") {
			t.Errorf("%v: exit %d\n%s", c, r.code, r.stderr)
		}
		if _, err := os.Stat(db); err == nil {
			t.Errorf("%v: %s was written", c, db)
		}
	}
}

// A program that runs when the limit is reached is killed (the extractors are started this way).
func TestStopMemoryKillsARunningProgram(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("there is no sleep to run")
	}
	s := newMemoryStop(1000)
	defer s.cancel()
	cmd := s.command("sleep", "60")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	s.check(1000)
	if err := cmd.Wait(); err == nil || time.Since(start) > 30*time.Second {
		t.Errorf("Wait after %v: %v, want an error at once", time.Since(start), err)
	}
}

// Once the limit is reached no extraction is started (the extractor may still be asked its --version).
func TestStopMemoryStartsNoExtraction(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("a shell script stands for the extractor")
	}
	dir := t.TempDir()
	for name, body := range map[string]string{"pubspec.yaml": "name: p\n", "lib/a.dart": "void main() {}\n"} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	script := filepath.Join(t.TempDir(), "extractor")
	log := script + ".log"
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho \"$1\" >> '"+log+"'\n[ \"$1\" = --version ] || exec sleep 60\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	r := runStage(t, dir, "", "analyze", "-lang", "dart", "-dart-extractor", script, "-stop-memory", "1MiB")
	checkStopped(t, r, stageExtract)
	args, err := os.ReadFile(log)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	for _, a := range strings.Fields(string(args)) {
		if a != "--version" {
			t.Errorf("the extractor was run with %s", a)
		}
	}
}

// A saved IR that is being read when the limit is reached ends the run as the reading of code does.
func TestStopMemoryReadingAnIRFile(t *testing.T) {
	t.Parallel()
	dir := genTarget(t)
	out := filepath.Join(t.TempDir(), "ir.jsonl")
	cmd := exec.Command(binary, "debug", "extract", "./...")
	cmd.Dir = dir
	ir, err := cmd.Output()
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if err := os.WriteFile(out, ir, 0o644); err != nil {
		t.Fatal(err)
	}
	r := runStage(t, dir, stageExtract, "analyze", "-ir", out, "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-stop-memory", "64GiB")
	checkStopped(t, r, stageExtract)
	// the read failed because it was stopped: that is not said as a failure of its own
	if strings.Contains(r.stderr, "had failed") {
		t.Errorf("the stop is said as a failed read:\n%s", r.stderr)
	}
}

// A read that failed for a reason of its own is said when the limit is reached too, and the run ends as a stopped one.
func TestStopMemorySaysAFailedRead(t *testing.T) {
	t.Parallel()
	missing := filepath.Join(t.TempDir(), "missing.jsonl")
	r := runStage(t, t.TempDir(), stageExtract, "analyze", "-ir", missing, "-stop-memory", "64GiB")
	checkStopped(t, r, stageExtract)
	if !strings.Contains(r.stderr, "had failed") || !strings.Contains(r.stderr, "missing.jsonl") {
		t.Errorf("stderr does not say why the read failed:\n%s", r.stderr)
	}
}

// The commands that answer from an analysis say that theirs was stopped before it: no answer is read as "nothing there".
func TestStopMemoryBeforeTheAnswer(t *testing.T) {
	t.Parallel()
	dir := genTarget(t)
	command := func(stage string, args ...string) (int, []byte, string) {
		t.Helper()
		cmd := exec.Command(binary, args...)
		cmd.Stdin, cmd.Dir = noInput(), dir
		cmd.Env = append(os.Environ(), stopStageEnv+"="+stage)
		var out, errb bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errb
		var ee *exec.ExitError
		if err := cmd.Run(); err != nil && !errors.As(err, &ee) {
			t.Fatalf("%v: %v", args, err)
		}
		return cmd.ProcessState.ExitCode(), out.Bytes(), errb.String()
	}
	// a finding of a complete run is the bookmark of resolve and names the sink of query
	code, out, stderr := command("", "analyze", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./...")
	var full struct {
		Findings []struct {
			Sink struct {
				Symbol string `json:"symbol"`
			} `json:"sink"`
		} `json:"findings"`
	}
	if err := json.Unmarshal(out, &full); err != nil || code != 0 || len(full.Findings) == 0 {
		t.Fatalf("analyze: exit %d, %v\n%s", code, err, stderr)
	}
	bookmarks := filepath.Join(t.TempDir(), "bookmarks.json")
	if err := os.WriteFile(bookmarks, out, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"query", "-sink", full.Findings[0].Sink.Symbol},
		{"resolve", "-bookmarks", bookmarks},
		{"models", "coverage"},
	} {
		code, out, stderr := command(stageLoad, append(args, "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-stop-memory", "64GiB", "./...")...)
		var ans struct {
			Incomplete bool              `json:"incomplete"`
			Reasons    []string          `json:"incomplete_reasons"`
			Findings   []json.RawMessage `json:"findings"`
			Symbols    []json.RawMessage `json:"symbols"`
			Results    []struct {
				Status string `json:"status"`
				Reason string `json:"reason"`
			} `json:"results"`
		}
		if err := json.Unmarshal(out, &ans); err != nil {
			t.Fatalf("%v: exit %d, %v\n%s", args, code, err, stderr)
		}
		if code != exitIncomplete || !ans.Incomplete || !slices.Equal(ans.Reasons, []string{"memory"}) || !strings.Contains(stderr, "at the load stage") {
			t.Errorf("%v: exit %d, incomplete %v %v\n%s", args, code, ans.Incomplete, ans.Reasons, stderr)
		}
		if len(ans.Findings) != 0 || len(ans.Symbols) != 0 {
			t.Errorf("%v: %d findings and %d symbols of no analysis", args, len(ans.Findings), len(ans.Symbols))
		}
		if args[0] == "resolve" {
			if len(ans.Results) != len(full.Findings) {
				t.Fatalf("resolve: %d results for %d bookmarks", len(ans.Results), len(full.Findings))
			}
			for _, res := range ans.Results {
				if res.Status != report.StatusUnresolved || res.Reason != report.ReasonNotAnalysed {
					t.Errorf("resolve: %s %s, want unresolved, not_analyzed", res.Status, res.Reason)
				}
			}
		}
	}
}
