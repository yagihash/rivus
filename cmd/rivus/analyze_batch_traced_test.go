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
// check can take its analyze step from a batch: the check over it gives the result it gives with the run alone. The graphs are compared byte for byte; the
// traced files are compared and must exist (the override wrote to the job's path). What the analysis followed at calls of function values is found for
// Dart only (funccells.go), so a Go fixture's traced file is empty in both runs: only its being written is checked here.
func TestBatchJobHasTheTracedCallsAndGraphOfTheRunAlone(t *testing.T) {
	t.Parallel()
	dir, names := batchModule(t)
	// d passes a function value on, so that its graph has a call through one
	if err := os.MkdirAll(filepath.Join(dir, "fx", "d"), 0o755); err != nil {
		t.Fatal(err)
	}
	src := "package main\n\nfunc source() string { return \"s\" }\nfunc sink(v string) {}\n\nfunc apply(f func(string), v string) { f(v) }\n\nfunc main() {\n\tapply(sink, source())\n}\n"
	rules := "ruleset: t@1\nsources:\n  - symbol: example.com/bt/fx/d.source\n    labels: [t]\nsinks:\n  - symbol: example.com/bt/fx/d.sink\n    args: [0]\n    category: t\n"
	if err := os.WriteFile(filepath.Join(dir, "fx", "d", "main.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "d.rules.yaml"), []byte(rules), 0o644); err != nil {
		t.Fatal(err)
	}
	names = append(names, "d")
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
		var graphs [2][]byte
		for i, db := range []string{".alone.db", ".batch.db"} {
			out, err := exec.Command(binary, "graph", "calls", "-db", filepath.Join(dir, n+db), "--include-deps").Output()
			if err != nil || len(out) == 0 {
				t.Fatalf("%s%s: graph calls: %v", n, db, err)
			}
			if _, err := graphcheck.ParseCalls(out); err != nil {
				t.Fatal(err)
			}
			graphs[i] = out
		}
		if !bytes.Equal(graphs[0], graphs[1]) {
			t.Errorf("%s: the graph of the batch differs from the one of the run alone\nalone: %s\nbatch: %s", n, graphs[0], graphs[1])
		}
	}
}
