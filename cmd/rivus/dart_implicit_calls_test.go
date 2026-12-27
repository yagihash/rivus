package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The calls that Dart source makes without writing them (testdata/dart/cases/implicitcalls, the output of the real Dart
// extractor): the constructor that a class has by default, the toString of an interpolated value, the operators of a pattern,
// a redirecting factory, the initializer that a first read runs, and the iterator of an Iterable. Each is an edge of the call
// graph, or a call that says it has no callee (an uncertainty at the place), and not nothing.
func TestDartGraphCallsImplicit(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "implicitcalls"))
	if err != nil {
		t.Fatal(err)
	}
	extractor, err := filepath.Abs(filepath.Join("..", "..", "extractor", "dart"))
	if err != nil {
		t.Fatal(err)
	}
	words := strings.Fields(dart)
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
	irFile := filepath.Join(tmp, "implicitcalls.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	rules := modelAndRules(t, `model: test/dart_implicit_calls
language: dart
labels:
  used_as: [{name: test/sink.test, means: a sink of test}]
entries:
- function: package:implicitcalls/main.dart#nothing
  value_from: [{at: result, label: http.request}]
- function: package:implicitcalls/main.dart#nosink
  used_as: [{at: args, label: test/sink.test}]
`, `rules:
- rule: test
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.test}]}]
`)
	db := filepath.Join(tmp, "g.db")
	runIn(t, binary, tmp, nil, append([]string{"index", "-ir", irFile, "-no-project-rules", "-db", db}, rules...)...)
	out := runIn(t, binary, tmp, nil, "graph", "calls", "-db", db)
	calls := parseCalls(t, out)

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
	// an edge from the function whose id ends with caller (at the line, when it is not 0) to the function whose id ends with callee
	hasEdge := func(caller string, line int, callee string) bool {
		for _, l := range calls {
			if !strings.HasSuffix(l.Caller, caller) || l.Callee == nil || !strings.HasSuffix(l.Callee.ID, callee) {
				continue
			}
			if line == 0 || strings.HasPrefix(l.Site, "lib/main.dart:"+strconv.Itoa(line)+":") {
				return true
			}
		}
		return false
	}
	// a call at the line that has no callee, whose name ends with name
	hasUnresolved := func(line int, name string) bool {
		for _, l := range calls {
			if l.Unresolved == "no_candidates" && strings.HasSuffix(l.Name, name) && strings.HasPrefix(l.Site, "lib/main.dart:"+strconv.Itoa(line)+":") {
				return true
			}
		}
		return false
	}
	edges := []struct {
		what, caller string
		line         int
		callee       string
	}{
		{"the default constructor calls the one of the superclass", "#Mid.new", 0, "#Base.new"},
		{"... through a mixin application that is written in `with`", "#Top.new", 0, "#Mid.new"},
		{"... of `class C = B with M;`", "#Alias.new", 0, "#Base.new"},
		{"the toString of an interpolated value", "#interpolated", lineOf("'is $t'"), "#Tag.toString"},
		{"the == of a constant pattern", "#matched", lineOf("case const Num(5)"), "#Num.=="},
		{"the operator of a relational pattern", "#matched", lineOf("case < const Num(3)"), "#Num.<"},
		{"a call of a redirecting factory goes to the constructor it redirects to", "#made", lineOf("Dot.one();"), "#Dot._"},
		{"a call of the default constructor is an edge too", "#made", 0, "#Dot._"},
	}
	for _, e := range edges {
		if !hasEdge(e.caller, e.line, e.callee) {
			t.Errorf("%s: no edge from %s (line %d) to %s\n%s", e.what, e.caller, e.line, e.callee, out)
		}
	}
	if !hasUnresolved(lineOf("=> lazy;"), "#lazy$init") {
		t.Errorf("the first read of a variable whose initializer calls something says nothing\n%s", out)
	}
	// the body of the sync* function runs in the loop (dart_syncstar_test.go has the other shapes)
	if !hasEdge("#total", lineOf("in gen()"), "#gen") {
		t.Errorf("the loop over the Iterable of a sync* function has no edge to it\n%s", out)
	}
}
