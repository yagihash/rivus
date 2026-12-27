package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// rawFindingsOf is the findings of an analyze report as the output wrote them (the steps of each path included).
func rawFindingsOf(t *testing.T, out []byte) []byte {
	t.Helper()
	var r struct {
		Findings json.RawMessage `json:"findings"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatal(err)
	}
	if len(r.Findings) < 3 {
		t.Fatalf("no findings:\n%s", out)
	}
	return r.Findings
}

// checkGraphKeepsPaths: -graph changes the program after the analysis (the candidates of the calls of function values are set
// in it, SetCellCandidates), and the steps of a path are made from the rope when the output is written, so a path must come out
// the same with it as without it.
func checkGraphKeepsPaths(t *testing.T, dir string, env []string, args ...string) {
	t.Helper()
	without := runIn(t, binary, dir, env, append([]string{"analyze"}, args...)...)
	with := runIn(t, binary, dir, env, append([]string{"analyze", "-db", filepath.Join(t.TempDir(), "g.db")}, args...)...)
	a, b := rawFindingsOf(t, without), rawFindingsOf(t, with)
	if !bytes.Contains(a, []byte(`"steps"`)) {
		t.Fatalf("no path in the findings:\n%s", a)
	}
	if !bytes.Equal(a, b) {
		t.Errorf("the findings differ with -graph:\n--- without\n%s\n--- with\n%s", a, b)
	}
}

func TestGoGraphKeepsFindingPaths(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/fv\n\ngo 1.22\n")
	write(t, filepath.Join(dir, "main.go"), `package main

import (
	"net/http"
	"os/exec"
)

type box struct{ f func(string) }

func (b box) run(v string) { b.f(v) }

func main() {
	http.HandleFunc("/", h)
	http.ListenAndServe(":0", nil)
}

func h(w http.ResponseWriter, r *http.Request) {
	b := box{f: func(s string) { exec.Command("sh", "-c", s).Run() }}
	b.run(r.FormValue("x"))
}
`)
	checkGraphKeepsPaths(t, dir, nil, "./...")
}

func TestDartGraphKeepsFindingPaths(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	extractor, err := filepath.Abs("../../extractor/dart")
	if err != nil {
		t.Fatal(err)
	}
	words := strings.Fields(dart)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "pubspec.yaml"), "name: fs\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\n")
	rules := modelAndRules(t, `model: test/analyze_graph_paths
language: dart
labels:
  used_as: [{name: test/sink.cmd, means: a sink of cmd}]
entries:
- function: package:fs/lib.dart#source
  value_from: [{at: result, label: http.request}]
- function: package:fs/lib.dart#sink
  used_as: [{at: arg0, label: test/sink.cmd}]
`, `rules:
- rule: cmd
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.cmd}]}]
`)
	write(t, filepath.Join(dir, "lib/lib.dart"), `String source() => 'x';
void sink(Object o) {}
typedef H = void Function(String);
class Box {
  final H f;
  Box(this.f);
  void run(String v) {
    f(v);
  }
}
void caller() { final b = Box((x) { sink(x); }); b.run(source()); }
void direct() { final g = (String x) { sink(x); }; g(source()); }
`)
	get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get")...)
	get.Dir = dir
	if out, err := get.CombinedOutput(); err != nil {
		t.Fatalf("dart pub get: %v\n%s", err, out)
	}
	env := []string{"RIVUS_DART_EXTRACTOR=" + dart + " run " + filepath.Join(extractor, "bin", "rivus_dart.dart")}
	checkGraphKeepsPaths(t, dir, env, append(rules, "./...")...)
}
