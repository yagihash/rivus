package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/graphcheck"
)

// A batch job with traced_calls writes the traced-calls file and the graph (-db) that its run alone writes (RIVUS_INTERNAL_TRACED_CALLS), so that the drift
// check can take its analyze step from a batch: the check over it gives the result it gives with the run alone.
func TestBatchJobHasTheTracedCallsAndGraphOfTheRunAlone(t *testing.T) {
	t.Parallel()
	dir, names := batchModule(t)
	type job struct {
		Args        []string `json:"args"`
		Output      string   `json:"output"`
		TracedCalls string   `json:"traced_calls"`
	}
	args := func(n, db string) []string {
		return []string{"-no-builtin-sources-sinks", "-no-project-rules", "-rules", filepath.Join(dir, n+".rules.yaml"), "-db", db, "-C", filepath.Join(dir, "fx", n)}
	}
	var jobs []job
	for _, n := range names {
		jobs = append(jobs, job{args(n, filepath.Join(dir, n+".batch.db")), filepath.Join(dir, n+".batch.json"), filepath.Join(dir, n+".batch.traced")})
	}
	spec, _ := json.Marshal(map[string]any{"root": dir, "patterns": []string{"./fx/..."}, "jobs": jobs})
	specFile := filepath.Join(dir, "batch.json")
	if err := os.WriteFile(specFile, spec, 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(binary, "analyze", "-batch", specFile).CombinedOutput(); err != nil {
		t.Fatalf("analyze -batch: %v\n%s", err, out)
	}
	for _, n := range names {
		alone := filepath.Join(dir, n+".alone.traced")
		cmd := exec.Command(binary, append([]string{"analyze"}, args(n, filepath.Join(dir, n+".alone.db"))...)...)
		cmd.Env = append(os.Environ(), "RIVUS_INTERNAL_TRACED_CALLS="+alone)
		if err := cmd.Run(); err != nil {
			t.Fatalf("%s alone: %v", n, err)
		}
		a, _ := os.ReadFile(alone)
		b, err := os.ReadFile(filepath.Join(dir, n+".batch.traced"))
		if err != nil || !bytes.Equal(a, b) {
			t.Errorf("%s: traced calls of the batch %q (%v), of the run alone %q", n, b, err, a)
		}
		for _, db := range []string{".alone.db", ".batch.db"} {
			out, err := exec.Command(binary, "graph", "calls", "-db", filepath.Join(dir, n+db), "--include-deps").Output()
			if err != nil || len(out) == 0 {
				t.Fatalf("%s%s: graph calls: %v", n, db, err)
			}
			if _, err := graphcheck.ParseCalls(out); err != nil {
				t.Fatal(err)
			}
		}
	}
}
