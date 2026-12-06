package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// callSet reads the lines of "rivus graph calls" of a graph file as a set.
func callSet(t *testing.T, dir, db string) map[string]bool {
	t.Helper()
	set := map[string]bool{}
	for _, ln := range bytes.Split(bytes.TrimSpace(runIn(t, binary, dir, nil, "graph", "calls", "-graph", db)), []byte("\n")) {
		set[string(ln)] = true
	}
	return set
}

// checkAnalyzeGraph: "rivus analyze -graph" writes the graph that "rivus index -taint" writes (the same lines of "graph calls": the taint layer
// adds the functions that a cell of a function value holds as candidates), and every line of the structure layer of "rivus index" is in it, but
// the calls of function values that it resolves: those lines may differ (the structure layer leaves them unresolved).
func checkAnalyzeGraph(t *testing.T, dir string, args ...string) {
	t.Helper()
	tmp := t.TempDir()
	idx, idxT, an := filepath.Join(tmp, "i.db"), filepath.Join(tmp, "t.db"), filepath.Join(tmp, "a.db")
	runIn(t, binary, dir, nil, append([]string{"index", "-graph", idx}, args...)...)
	runIn(t, binary, dir, nil, append([]string{"index", "-taint", "-o", filepath.Join(tmp, "i.json"), "-graph", idxT}, args...)...)
	stdout := runIn(t, binary, dir, nil, append([]string{"analyze", "-detail", "summary", "-graph", an}, args...)...)
	if !bytes.Contains(stdout, []byte(`"summary"`)) {
		t.Errorf("analyze -graph printed no summary:\n%s", stdout)
	}
	a, at := callSet(t, dir, an), callSet(t, dir, idxT)
	if len(a) == 0 {
		t.Fatal("no call in the graph of analyze")
	}
	for l := range at {
		if !a[l] {
			t.Errorf("only in index -taint: %s", l)
		}
	}
	for l := range a {
		if !at[l] {
			t.Errorf("only in analyze -graph: %s", l)
		}
	}
	// the lines of the structure layer: a call that it resolves is resolved the same way by analyze; one that it leaves unresolved may get edges
	for l := range callSet(t, dir, idx) {
		if !a[l] && !strings.Contains(l, `"unresolved"`) {
			t.Errorf("a resolved call of index is not in analyze -graph: %s", l)
		}
	}
}

func TestAnalyzeGraphGo(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/c\n\ngo 1.21\n")
	write(t, filepath.Join(dir, "fixture.go"), `package main

type S interface{ Do() }
type A struct{}

func (A) Do() {}

type H struct{ f func(int) int }

func inc(x int) int { return x + 1 }

func main() {
	var s S = A{}
	s.Do()
	h := H{f: inc}
	_ = h.f(1)
	g := inc
	_ = g(2)
}
`)
	checkAnalyzeGraph(t, dir, "./...")
}

func TestAnalyzeGraphDart(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	ensureDartSamplePub(t, dart)
	extractor, _ := filepath.Abs("../../extractor/dart")
	words := strings.Fields(dart)
	cmd := exec.Command(words[0], append(words[1:], "run", "bin/rivus_dart.dart", "test/sample")...)
	cmd.Dir = extractor
	stream, err := cmd.Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	dir := t.TempDir()
	irFile := filepath.Join(dir, "p.jsonl")
	os.WriteFile(irFile, stream, 0o644)
	rules, _ := filepath.Abs("../../extractor/dart/test/sample/rules.yaml")
	checkAnalyzeGraph(t, dir, "-ir", irFile, "-rules", rules, "-no-project-rules")
}
