package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// The candidates of a call of a function value of a function type (testdata/dart/cases/functype, the output of the real Dart
// extractor): the functions whose type is not a subtype of the type of the value are left out; a generic function, an instance
// method, a value of type Function, and a call that would be left with nothing keep every function that flowed.
func TestDartGraphCallsFuncType(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "functype"))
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
	irFile := filepath.Join(tmp, "functype.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	rules := modelAndRules(t, `model: test/dart_functype
language: dart
labels:
  used_as: [{name: test/sink.test, means: a sink of test}]
entries:
- function: package:functype/main.dart#nothing
  value_from: [{at: result, label: http.request}]
- function: package:functype/main.dart#nosink
  used_as: [{at: args, label: test/sink.test}]
`, `rules:
- rule: test
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.test}]}]
`)
	db := filepath.Join(tmp, "g.db")
	runIn(t, binary, tmp, nil, append([]string{"index", "-ir", irFile, "-no-project-rules", "-db", db}, rules...)...)
	out := runIn(t, binary, tmp, nil, "graph", "calls", "-db", db)

	// per caller (the name after #): the callees of its calls of a function value (the name after #, a closure as "closure")
	got := map[string][]string{}
	for _, l := range parseCalls(t, out) {
		if l.Kind != "value" || l.Callee == nil {
			continue
		}
		caller := l.Caller[strings.LastIndex(l.Caller, "#")+1:]
		callee := l.Callee.ID[strings.LastIndex(l.Callee.ID, "#")+1:]
		if strings.HasPrefix(callee, caller+"$") {
			callee = "closure"
		}
		got[caller] = append(got[caller], callee)
	}
	for caller := range got {
		sort.Strings(got[caller])
	}
	want := map[string][]string{
		"c_typed":   {"inc"},
		"c_closure": {"inc"},
		"c_kept":    {"Box.m$bound", "inc", "same"},
		"c_untyped": {"inc", "name"},
		"c_none":    {"name"},
		// the constructors: of a class that is not generic, and of a generic one torn off with another type argument elsewhere
		"c_ctor":        {"Plain.new", "mkP"},
		"c_genericCtor": {"Foo.new", "mkS"},
	}
	for caller, w := range want {
		if !reflect.DeepEqual(got[caller], w) {
			t.Errorf("%s: value callees %v, want %v\n%s", caller, got[caller], w, out)
		}
	}
}
