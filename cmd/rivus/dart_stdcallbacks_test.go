package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The functions that the core library of Dart calls on the function values it is given (testdata/dart/cases/stdcallbacks, the output of
// the real Dart extractor): the call graph has an implicit edge from the call to the closure, the tear-off or the constructor, made from
// the rows of calls of the built-in model (the table that `rivus analyze` reads too). A function value that is not known says so.
func TestDartGraphCallsCoreCallbacks(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "stdcallbacks"))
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
	irFile := filepath.Join(tmp, "stdcallbacks.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	rules := modelAndRules(t, `model: test/dart_stdcallbacks
language: dart
labels:
  used_as: [{name: test/sink.test, means: a sink of test}]
entries:
- function: package:stdcallbacks/main.dart#nothing
  value_from: [{at: result, label: http.request}]
- function: package:stdcallbacks/main.dart#nosink
  used_as: [{at: args, label: test/sink.test}]
`, `rules:
- rule: test
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.test}]}]
`)
	db := filepath.Join(tmp, "g.db")
	runIn(t, binary, tmp, nil, append([]string{"index", "-ir", irFile, "-no-project-rules", "-db", db}, rules...)...)
	out := runIn(t, binary, tmp, nil, "graph", "calls", "-db", db)

	// per caller (the name after #): the implicit callees, and whether a call says its callee may be more
	callees := map[string][]string{}
	unknown := map[string]bool{}
	for _, ln := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		var l implicitLine
		if err := json.Unmarshal([]byte(ln), &l); err != nil {
			t.Fatalf("%v: %s", err, ln)
		}
		name := l.Caller[strings.LastIndex(l.Caller, "#")+1:]
		switch {
		case l.Implicit && l.Callee != nil:
			callees[name] = append(callees[name], l.Callee.ID[strings.LastIndex(l.Callee.ID, "#")+1:])
		case l.Unresolved == "implicit_callee_unknown":
			unknown[name] = true
		}
	}
	for _, c := range []struct {
		caller string
		want   string // the suffix of the one implicit callee
	}{
		{"c_forEach", "c_forEach$1"},
		{"c_mapList", "c_mapList$1"},
		{"c_where", "c_where$1"},
		{"c_sortCb", "c_sortCb$1"},
		{"c_tearoff", "use"},
		{"c_ctorRef", "Item.new"},
		{"c_sortTearoff", "byLength"},
	} {
		got := callees[c.caller]
		if len(got) != 1 || got[0] != c.want || unknown[c.caller] {
			t.Errorf("%s: implicit callees %v, unknown %v; want [%s]\n%s", c.caller, got, unknown[c.caller], c.want, out)
		}
	}
	if len(callees["c_unknown"]) != 0 || !unknown["c_unknown"] {
		t.Errorf("c_unknown: implicit callees %v, unknown %v; want none, and the mark implicit_callee_unknown\n%s", callees["c_unknown"], unknown["c_unknown"], out)
	}
}
