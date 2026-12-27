package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The candidates of a call of an instance member (testdata/dart/cases/recvtype, the output of the real Dart extractor) are made
// from the static type of the receiver, for a method, a getter, a setter, an operator, an index and a section of a cascade: a call
// on an MA (`MA = Mid with A`) reaches A's member only, not B's that AB (which applies A too) has; so do a relational pattern and
// a field of an object pattern. `o == eq` of an Object reaches the == that a class of the program overrides it with.
func TestDartGraphCallsReceiverType(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "recvtype"))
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
	irFile := filepath.Join(tmp, "recvtype.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	rules := modelAndRules(t, `model: test/dart_recvtype
language: dart
labels:
  used_as: [{name: test/sink.test, means: a sink of test}]
entries:
- function: package:recvtype/main.dart#nothing
  value_from: [{at: result, label: http.request}]
- function: package:recvtype/main.dart#nosink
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
	// the line of each call, by the comment at its end
	lines := map[int]string{}
	for i, l := range strings.Split(string(src), "\n") {
		if at := strings.Index(l, "// c_"); at >= 0 {
			lines[i+1] = strings.TrimSpace(l[at+3:])
		}
	}
	got := map[string][]string{}
	for _, l := range parseCalls(t, out) {
		if l.Callee == nil {
			continue
		}
		parts := strings.Split(l.Site, ":")
		var name string
		var ok bool
		switch {
		case strings.HasSuffix(l.Caller, "#A.who$bound"):
			// the call of the bound function has no place: the source does not write it
			name, ok = "bound", true
		case len(parts) < 2:
			continue
		default:
			n, _ := strconv.Atoi(parts[1])
			name, ok = lines[n]
		}
		if !ok || l.Kind == "static" && strings.HasSuffix(l.Callee.ID, ".new") {
			continue
		}
		got[name] = append(got[name], l.Callee.ID[strings.LastIndex(l.Callee.ID, "#")+1:])
	}
	for name := range got {
		sort.Strings(got[name])
	}
	want := map[string][]string{
		"c_method":     {"A.who"},
		"c_getter":     {"A.name"},
		"c_setter":     {"A.name="},
		"c_plus":       {"A.+"},
		"c_neg":        {"A.unary-"},
		"c_index":      {"A.[]"},
		"c_cascade":    {"A.who"},
		"c_other":      {"B.who"},
		"c_relational": {"A.<"},
		"c_objfield":   {"A.name"},
		"c_objeq":      {"Eq.=="},
		// the function of the tear-offs `ma.who` and `x.who` (an A that is an AB)
		"bound": {"A.who", "B.who"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("callees by call: got %v, want %v\n%s", got, want, out)
	}
}
