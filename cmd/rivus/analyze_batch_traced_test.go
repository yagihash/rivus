package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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
	const model = `model: test/batch_traced
language: go
labels:
  value_from: [{name: test/source.t, means: a source of t}]
  used_as: [{name: test/sink.t, means: a sink of t}]
entries:
- function: example.com/bt/fx/d.source
  value_from: [{at: result, label: test/source.t}]
- function: example.com/bt/fx/d.sink
  used_as: [{at: arg0, label: test/sink.t}]
`
	const rules = `rules:
- rule: t
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.t}]}]
`
	if err := os.WriteFile(filepath.Join(dir, "fx", "d", "main.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	for file, text := range map[string]string{"d.rules.yaml": model, "d.pairs.yaml": rules} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	names = append(names, "d")
	type job struct {
		Args        []string `json:"args"`
		Output      string   `json:"output"`
		TracedCalls string   `json:"traced_calls"`
	}
	args := func(n, db string) []string {
		out := []string{"-no-builtin-sources-sinks", "-no-project-rules", "-rules", filepath.Join(dir, n+".rules.yaml"), "-db", db, "-C", filepath.Join(dir, "fx", n)}
		if n == "d" {
			out = append(out, "-rules", filepath.Join(dir, "d.pairs.yaml"))
		}
		return out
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

// A traced-calls file that cannot be written is said with what named it: the job of the batch, or the environment.
func TestTracedCallsErrorNamesWhatAskedForTheFile(t *testing.T) {
	t.Parallel()
	dir, names := batchModule(t)
	bad := filepath.Join(dir, "no-such-dir", "traced")
	args := []string{"-no-builtin-sources-sinks", "-no-project-rules", "-rules", filepath.Join(dir, names[0]+".rules.yaml"), "-C", filepath.Join(dir, "fx", names[0])}
	spec, _ := json.Marshal(map[string]any{"root": dir, "patterns": []string{"./fx/..."}, "jobs": []map[string]any{{"args": args, "output": filepath.Join(dir, "out.json"), "traced_calls": bad}}})
	specFile := filepath.Join(dir, "batch.json")
	if err := os.WriteFile(specFile, spec, 0o644); err != nil {
		t.Fatal(err)
	}
	alone := exec.Command(binary, append([]string{"analyze"}, args...)...)
	alone.Env = append(os.Environ(), "RIVUS_INTERNAL_TRACED_CALLS="+bad)
	for want, cmd := range map[string]*exec.Cmd{
		"rivus: traced_calls of the -batch job: ": exec.Command(binary, "analyze", "-batch", specFile),
		"rivus: RIVUS_INTERNAL_TRACED_CALLS: ":    alone,
	} {
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			t.Fatalf("%v\n%s", err, &stderr)
		}
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("stderr has no %q:\n%s", want, &stderr)
		}
	}
}
