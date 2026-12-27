package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The output of the real Dart extractor, not an IR written by hand (TestGraphCallsKindOfDartSingleCandidate): in
// testdata/dart/cases/closedcall the call of a member of a class of the project that has one implementation is an "interface"
// call with one candidate in `rivus graph calls`, and the call of a member that two classes implement stays with two candidates.
func TestDartGraphCallsClosedWorld(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "closedcall"))
	if err != nil {
		t.Fatal(err)
	}
	extractor, err := filepath.Abs(filepath.Join("..", "..", "extractor", "dart"))
	if err != nil {
		t.Fatal(err)
	}
	words := strings.Fields(dart)
	// the package has no dependency: pub resolves it without the network
	if _, err := os.Stat(filepath.Join(dir, ".dart_tool", "package_config.json")); err != nil {
		get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get", "--offline")...)
		get.Dir = dir
		if out, err := get.CombinedOutput(); err != nil {
			t.Fatalf("pub get: %v\n%s", err, out)
		}
	}
	cmd := exec.Command(words[0], append(append([]string{}, words[1:]...), "run", "bin/rivus_dart.dart", dir)...)
	cmd.Dir = extractor
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stream, err := cmd.Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v\n%s", err, stderr.String())
	}
	tmp := t.TempDir()
	irFile := filepath.Join(tmp, "closedcall.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	rules := modelAndRules(t, `model: test/dart_calls_kind
language: dart
labels:
  used_as: [{name: test/sink.test, means: a sink of test}]
entries:
- function: package:closedcall/main.dart#nothing
  value_from: [{at: result, label: http.request}]
- function: package:closedcall/main.dart#nosink
  used_as: [{at: args, label: test/sink.test}]
`, `rules:
- rule: test
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.test}]}]
`)
	db := filepath.Join(tmp, "g.db")
	runIn(t, binary, tmp, nil, append([]string{"index", "-ir", irFile, "-no-project-rules", "-db", db}, rules...)...)
	out := runIn(t, binary, tmp, nil, "graph", "calls", "-db", db)

	src, err := os.ReadFile(filepath.Join(dir, "lib", "main.dart"))
	if err != nil {
		t.Fatal(err)
	}
	lineOf := func(s string) int {
		for i, l := range strings.Split(string(src), "\n") {
			if strings.Contains(l, s) {
				return i + 1
			}
		}
		t.Fatalf("%q is not in main.dart", s)
		return 0
	}
	want := map[int]int{lineOf("g.greet('x')"): 1, lineOf("s.area();"): 2} // line -> candidates
	for _, l := range parseCalls(t, out) {
		for line, n := range want {
			if !strings.HasPrefix(l.Site, "lib/main.dart:"+strconv.Itoa(line)+":") {
				continue
			}
			if l.Candidates != n || (n == 1 && (l.Kind != "interface" || l.Callee == nil)) || (n == 2 && l.Kind == "static") {
				t.Errorf("%s: kind %q candidates %d callee %v, want %d candidates (one: an interface call)\n%s", l.Site, l.Kind, l.Candidates, l.Callee, n, out)
			}
			delete(want, line)
		}
	}
	if len(want) > 0 {
		t.Errorf("calls not found at lines %v\n%s", want, out)
	}
}
