package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/modelfile"
)

// shippedJobs is a module with a flow from a request to a command, and two sets of user files that make different
// things of it: "cancel" takes shipped sinks out, "sink" adds a sink of its own and keeps the shipped ones.
func shippedJobs(t *testing.T) (dir string, jobs map[string]batchJob) {
	t.Helper()
	dir = t.TempDir()
	write := func(name, text string) string {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	write("go.mod", "module example.com/sj\n\ngo 1.22\n")
	write("fx/main.go", "package main\n\nimport (\n\t\"net/http\"\n\t\"os/exec\"\n)\n\nfunc mine(v string) {}\n\nfunc handle(w http.ResponseWriter, r *http.Request) {\n\tv := r.FormValue(\"x\")\n\t_ = exec.Command(v).Run()\n\tmine(v)\n}\n\nfunc main() { http.HandleFunc(\"/\", handle) }\n")
	jobs = map[string]batchJob{}
	for name, files := range map[string][]string{
		"cancel": {
			write("cancel.yaml", "model: test/cancel\nlanguage: go\nentries:\n- cancel: os/exec.Command\n"),
			write("cancel.more.yaml", "model: test/cancel_more\nlanguage: go\nentries:\n- cancel: os/exec.CommandContext\n"),
		},
		"sink": {
			write("sink.yaml", "model: test/sink\nlanguage: go\nlabels:\n  used_as: [{name: test/sink.t, means: t}]\nentries:\n- function: example.com/sj/fx.mine\n  used_as: [{label: test/sink.t, at: arg0}]\n"),
			write("sink.rules.yaml", "rules:\n- rule: t\n  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.t}]}]\n"),
		},
	} {
		args := []string{"-no-project-rules", "-detail", "summary", "-C", filepath.Join(dir, "fx")}
		for _, f := range files {
			args = append(args, "-rules", f)
		}
		jobs[name] = batchJob{Args: args, Output: filepath.Join(dir, name+".out.json")}
	}
	return dir, jobs
}

// runShippedBatch runs the jobs of those names as one batch, in this process.
func runShippedBatch(t *testing.T, dir string, jobs map[string]batchJob, names ...string) {
	t.Helper()
	b := batchFile{Root: dir, Patterns: []string{"./fx/..."}}
	for _, n := range names {
		b.Jobs = append(b.Jobs, jobs[n])
	}
	spec, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "batch.json")
	if err := os.WriteFile(file, spec, 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := runBatch(file, &out); err != nil {
		t.Fatal(err)
	}
	var results []batchResult
	if err := json.Unmarshal(out.Bytes(), &results); err != nil || len(results) != len(names) {
		t.Fatalf("results: %v %s", err, out.Bytes())
	}
	for _, r := range results {
		if r.Exit != 0 || r.Error != "" {
			t.Fatalf("job %+v", r)
		}
	}
}

// The jobs of a batch share the shipped files, so what one job's files make of them must not reach the next: each job's
// report is the one of its run alone, in either order, and the shared files are what a new read of them says. Not
// parallel: the batch runs in this process.
func TestBatchWithUserFilesIsAsAlone(t *testing.T) {
	resetGC(t)
	dir, jobs := shippedJobs(t)
	alone := map[string][]byte{}
	flows := map[string]int{}
	for name, j := range jobs {
		out, err := exec.Command(binary, append([]string{"analyze"}, j.Args...)...).Output()
		if err != nil {
			t.Fatalf("%s alone: %v", name, err)
		}
		alone[name] = withoutClocksJSON(t, out)
		findings, _ := withoutClocks(t, out)["findings"].([]any)
		flows[name] = len(findings)
	}
	if flows["cancel"] != 0 || flows["sink"] < 2 { // the two files make different things of the same code
		t.Fatalf("findings alone: %v", flows)
	}
	for _, order := range [][]string{{"cancel", "sink"}, {"sink", "cancel"}} {
		runShippedBatch(t, dir, jobs, order...)
		for _, name := range order {
			got, err := os.ReadFile(jobs[name].Output)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(alone[name], withoutClocksJSON(t, got)) {
				t.Errorf("%v: the report of %s is not the one of the run alone\nalone: %s\nbatch: %s", order, name, alone[name], got)
			}
		}
	}
	shared, err := builtin.Shipped()
	if err != nil || len(shared) == 0 {
		t.Fatalf("shipped: %d files, %v", len(shared), err)
	}
	for _, p := range shared {
		if !reflect.DeepEqual(p, modelfile.Parse(p.File())) {
			t.Errorf("%s: the shared file was changed", p.File().Name)
		}
	}
}

// One process reads each shipped file once: a run with user files layers them more than once, and a batch once for each
// job. Runs on Go code read the Go files and the rule file alone. The count is of the process, so it is taken in one of
// its own.
func TestShippedFilesAreReadOnce(t *testing.T) {
	if os.Getenv("RIVUS_TEST_COUNT_PARSES") != "" {
		resetGC(t)
		dir, jobs := shippedJobs(t)
		if err := analyzeArgs(jobs["sink"].Args, io.Discard, 0, nil); err != nil {
			t.Fatal(err)
		}
		after := modelfile.BundledParses()
		runShippedBatch(t, dir, jobs, "cancel", "sink")
		batch := modelfile.BundledParses()
		shared, err := builtin.Shipped()
		if err != nil || len(shared) == 0 {
			t.Fatalf("shipped: %d files, %v", len(shared), err)
		}
		var names []string // of the Go files and the rule file
		for _, p := range shared {
			if lang := builtin.LanguageOf(p.File().Name); lang != "dart" && lang != "rust" {
				names = append(names, p.File().Name)
			}
		}
		if after != len(names) || batch != after {
			t.Errorf("parsed bundled files %d times after analyze and %d after the batch, want %d: %v", after, batch, len(names), slices.Sorted(slices.Values(names)))
		}
		// what is left is read now, for the first time
		if got := modelfile.BundledParses(); got != len(shared) {
			t.Errorf("parsed bundled files %d times in all, want %d", got, len(shared))
		}
		return
	}
	t.Parallel()
	cmd := exec.Command(os.Args[0], "-test.run=^TestShippedFilesAreReadOnce$", "-test.v")
	cmd.Env = append(os.Environ(), "RIVUS_TEST_COUNT_PARSES=1")
	out, err := cmd.CombinedOutput()
	if err != nil || !bytes.Contains(out, []byte("--- PASS: TestShippedFilesAreReadOnce")) {
		t.Fatalf("%v\n%s", err, out)
	}
}
