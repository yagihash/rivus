package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// A call that analyze follows to a function it found with the function values given by the caller (funcspec.go) is not an
// edge of the graph (the edges are what the general analysis found: the other would add edges that no call has), so the call
// says that it has more callees: a line of "implicit_callee_unknown" on the call that reads the function value from the field.
// A call that has all its edges (the closure called by name) says nothing.
func TestDartGraphCallsFuncSpecMarked(t *testing.T) {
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
	rules := modelAndRules(t, `model: test/dart_funcspec_graph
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
    f(v); // field-call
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
	db := filepath.Join(t.TempDir(), "g.db")
	runIn(t, binary, dir, env, append(append([]string{"index", "-flow"}, rules...), "-db", db, "./...")...)
	out := runIn(t, binary, dir, nil, "graph", "calls", "-db", db)
	// analyze finds the flow through the call that the graph has no edge for
	rep := runIn(t, binary, dir, env, append(append([]string{"analyze"}, rules...), "./...")...)
	if !strings.Contains(string(rep), `lib.dart#caller"`) {
		t.Errorf("analyze has no finding from caller:\n%s", rep)
	}
	line := func(marker string) int {
		src, err := os.ReadFile(filepath.Join(dir, "lib", "lib.dart"))
		if err != nil {
			t.Fatal(err)
		}
		for i, l := range strings.Split(string(src), "\n") {
			if strings.Contains(l, marker) {
				return i + 1
			}
		}
		t.Fatalf("%q is not in lib.dart", marker)
		return 0
	}
	fieldCall := line("field-call")
	marked, other, contexts := 0, 0, 0
	for _, l := range parseCalls(t, out) {
		if !strings.HasPrefix(l.Site, "lib/lib.dart:"+strconv.Itoa(fieldCall)+":") {
			if l.Unresolved == "implicit_callee_unknown" {
				other++
			}
			continue
		}
		if l.Unresolved == "implicit_callee_unknown" {
			marked++
		}
		if l.Context && l.Callee != nil && l.Callee.ID != "" {
			contexts++
		}
	}
	if contexts == 0 {
		t.Errorf("the call of the field at line %d has no callee line with \"context\": true, want the closure that analyze followed the call to\n%s", fieldCall, out)
	}
	if marked != 1 {
		t.Errorf("the call of the field at line %d has %d lines of implicit_callee_unknown, want 1\n%s", fieldCall, marked, out)
	}
	if other != 0 {
		t.Errorf("%d other calls say implicit_callee_unknown\n%s", other, out)
	}
}
