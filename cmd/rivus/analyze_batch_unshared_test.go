package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type unsharedJob struct {
	Args   []string `json:"args"`
	Output string   `json:"output"`
}

// runUnsharedBatch runs the batch of jobs with patterns and returns what it says of the load on standard error, which comes after
// what the jobs say ("": nothing). Every job has to succeed.
func runUnsharedBatch(t *testing.T, dir string, patterns []string, jobs []unsharedJob) string {
	t.Helper()
	spec, _ := json.Marshal(map[string]any{"root": dir, "patterns": patterns, "jobs": jobs})
	specFile := filepath.Join(t.TempDir(), "batch.json")
	if err := os.WriteFile(specFile, spec, 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(binary, "analyze", "-batch", specFile)
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("analyze -batch: %v\n%s", err, stderr.String())
	}
	var results []batchResult
	if err := json.Unmarshal(out.Bytes(), &results); err != nil || len(results) != len(jobs) {
		t.Fatalf("results: %v %s", err, out.String())
	}
	for i, r := range results {
		if r.Error != "" {
			t.Fatalf("job %d: %+v\n%s", i, r, stderr.String())
		}
	}
	if i := strings.Index(stderr.String(), "rivus: -batch:"); i >= 0 {
		return stderr.String()[i:]
	}
	return ""
}

// sameAsAlone checks that the report of each job is that of its own run: findings, notes and every count of it.
func sameAsAlone(t *testing.T, jobs []unsharedJob) (findings []int) {
	t.Helper()
	for i, j := range jobs {
		alone, err := exec.Command(binary, append([]string{"analyze"}, j.Args...)...).Output()
		if err != nil && exitCodeOf(err) != 4 {
			t.Fatalf("job %d alone: %v", i, err)
		}
		got, err := os.ReadFile(j.Output)
		if err != nil {
			t.Fatal(err)
		}
		a, b := withoutClocksJSON(t, alone), withoutClocksJSON(t, got)
		if !bytes.Equal(a, b) {
			t.Errorf("job %d %v: the report of the batch is not the one of the run alone\nalone: %s\nbatch: %s", i, j.Args, a, b)
		}
		f, _ := withoutClocks(t, got)["findings"].([]any)
		findings = append(findings, len(f))
	}
	return findings
}

func exitCodeOf(err error) int {
	if e, ok := err.(*exec.ExitError); ok {
		return e.ExitCode()
	}
	return -1
}

// unsharedModule adds to batchModule: d, whose flow goes through a package of the module outside of it, with a flow in a
// directory below it too; e, with a test file and a file that the build leaves out; bad, which does not type check; and a
// second module inside of the loaded directories.
func unsharedModule(t *testing.T) (dir string, job func(name, sub string, extra ...string) unsharedJob) {
	t.Helper()
	dir, _ = batchModule(t)
	write := func(name, text string) {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	main := "package main\n\nfunc source() string { return \"s\" }\nfunc sink(v string) {}\n\nfunc main() { sink(source()) }\n"
	write("shared/pass.go", "package shared\n\nfunc Pass(v string) string { return v }\n")
	write("fx/d/main.go", "package main\n\nimport \"example.com/bt/shared\"\n\nfunc source() string { return \"s\" }\nfunc sink(v string) {}\n\nfunc main() { sink(shared.Pass(source())) }\n")
	write("fx/d/sub/main.go", main)
	write("fx/e/main.go", main)
	write("fx/e/main_test.go", "package main\n\nimport \"testing\"\n\nfunc TestMain(t *testing.T) {}\n")
	write("fx/e/other.go", "//go:build never\n\npackage main\n")
	write("fx/bad/main.go", "package main\n\nfunc main() { var v int = \"s\"; _ = v }\n")
	write("fx/noimport/main.go", "package main\n\nimport \"example.com/bt/nothere\"\n\nfunc main() { nothere.F() }\n")
	write("fx/p/main.go", main)
	// a name by which the go command calls the package of fx/p another one, and a name of the whole module
	if err := os.Symlink("p", filepath.Join(dir, "fx", "ln")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(".", filepath.Join(dir, "whole")); err != nil {
		t.Fatal(err)
	}
	write("fx/other/go.mod", "module example.com/other\n\ngo 1.22\n")
	write("fx/other/main.go", main)
	rules, err := os.ReadFile(filepath.Join(dir, "c.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []struct{ name, pkg string }{{"d", "example.com/bt/fx/d"}, {"e", "example.com/bt/fx/e"}, {"other", "example.com/other"}, {"sub", "example.com/bt/fx/d/sub"}, {"ln", "example.com/bt/fx/ln"}} {
		text := bytes.ReplaceAll(rules, []byte("test/batch_c"), []byte("test/batch_"+m.name))
		write(m.name+".yaml", string(bytes.ReplaceAll(text, []byte("example.com/bt/fx/c"), []byte(m.pkg))))
	}
	out := t.TempDir()
	n := 0
	job = func(name, sub string, extra ...string) unsharedJob {
		n++
		args := []string{"-no-builtin-sources-sinks", "-no-project-rules", "-rules", filepath.Join(dir, "c.rules.yaml"), "-C", filepath.Join(dir, sub)}
		for _, r := range []string{"d", "e", "other", "sub", "ln"} {
			if r == name {
				args = append(args, "-rules", filepath.Join(dir, r+".yaml"))
			}
		}
		return unsharedJob{append(args, extra...), filepath.Join(out, fmt.Sprintf("%d.json", n))}
	}
	return dir, job
}

// A batch whose jobs all share the load says nothing, also for the pattern ".", which reads the one package of the
// directory: the report is that of the run alone, whatever the directory holds.
func TestBatchSharesDotAndSaysNothing(t *testing.T) {
	t.Parallel()
	dir, job := unsharedModule(t)
	jobs := []unsharedJob{
		job("d", "fx/d", "."),
		job("d", "fx/d", "./..."),
		job("e", "fx/e", "."),
		job("e", "shared", "."),
	}
	// shared is loaded too: the last job is of a directory outside of fx
	if stderr := runUnsharedBatch(t, dir, []string{"./fx/...", "./shared/..."}, jobs); stderr != "" {
		t.Errorf("every job shares the load, but standard error says:\n%s", stderr)
	}
	findings := sameAsAlone(t, jobs)
	// the flow of d is found, and that of the directory below it only with ./...
	if findings[0] != 1 || findings[1] != 1 || findings[2] != 1 {
		t.Errorf("findings per job: %v", findings)
	}

	// a pattern of the batch with an absolute DIRECTORY is shared as well
	jobs = []unsharedJob{job("e", "fx/e", ".")}
	if stderr := runUnsharedBatch(t, dir, []string{filepath.Join(dir, "fx") + "/..."}, jobs); stderr != "" {
		t.Errorf("an absolute pattern: standard error says:\n%s", stderr)
	}
	sameAsAlone(t, jobs)

	// a link above the module root, which the batch and the job both go through, changes nothing
	above := filepath.Join(t.TempDir(), "above")
	if err := os.Symlink(dir, above); err != nil {
		t.Fatal(err)
	}
	linked := job("e", "fx/e", ".")
	linked.Args[slices.Index(linked.Args, "-C")+1] = filepath.Join(above, "fx", "e")
	jobs = []unsharedJob{linked}
	if stderr := runUnsharedBatch(t, above, []string{"./fx/..."}, jobs); stderr != "" {
		t.Errorf("a link above the module root: standard error says:\n%s", stderr)
	}
	sameAsAlone(t, jobs)
}

// Each reason for a load of its own is said once, with how many jobs had it and the first of them, and the reports are
// still those of the runs alone.
func TestBatchSaysWhyJobsDidNotShareTheLoad(t *testing.T) {
	t.Parallel()
	dir, job := unsharedModule(t)
	jobs := []unsharedJob{
		job("e", "fx/e", "."),
		job("other", "fx/other", "."),
		job("d", "fx/d", "./sub/..."),
		job("other", "fx/other"),
		job("d", "fx/d", "-body-replaced", "example.com/bt/shared"),
		job("e", "fx/e", "-tests"),
		job("e", "fx/e", "-no-deps"),
		job("e", "fx/e", "-own-packages-only"),
		job("e", "shared", "."),
		job("e", "fx/bad", "."),
		job("e", "fx/noimport", "."),
		job("ln", "fx/ln", "."),
		job("ln", "fx/ln"),
		job("e", "whole/fx/e", "."),
	}
	want := "rivus: -batch: 13 of 14 jobs did not share the load of the packages (each loaded its own, which is slower):\n"
	for _, r := range []struct {
		count, first int
		why          string
	}{
		{3, 1, "the shared load has no package there (another module, or not under its patterns)"},
		{1, 2, "the patterns to analyse are neither . nor ./..."},
		{1, 4, "the rules leave out the body of a dependency"},
		{1, 5, "-tests was given"},
		{1, 6, "-no-deps was given"},
		{1, 7, "-own-packages-only was given"},
		{2, 9, "the pattern is . and a package has load errors, which the shared load would word differently"},
		{3, 11, "the shared load reached the directory by another path (a symbolic link), which would name packages or files differently"},
	} {
		want += fmt.Sprintf("  %d: %s (first: job %d, output %s)\n", r.count, r.why, r.first, jobs[r.first].Output)
	}
	if got := runUnsharedBatch(t, dir, []string{"./fx/..."}, jobs); got != want {
		t.Errorf("standard error:\n%s\nwant:\n%s", got, want)
	}
	// the rules of the linked name find the flow, as in the run alone
	if findings := sameAsAlone(t, jobs); findings[11] != 1 || findings[12] != 1 {
		t.Errorf("findings per job: %v", findings)
	}

	// a pattern of the batch that is not DIRECTORY/... leaves nothing to share
	jobs = []unsharedJob{job("e", "fx/e", ".")}
	want = fmt.Sprintf("rivus: -batch: 1 of 1 jobs did not share the load of the packages (each loaded its own, which is slower):\n  1: the patterns of the shared load are not all DIRECTORY/... (first: job 0, output %s)\n", jobs[0].Output)
	if got := runUnsharedBatch(t, dir, []string{"./fx/e"}, jobs); got != want {
		t.Errorf("standard error:\n%s\nwant:\n%s", got, want)
	}
}
