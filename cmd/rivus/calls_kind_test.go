package main

import (
	"os"
	"path/filepath"
	"testing"
)

// The kind of a call in "rivus graph calls" is how the call is written, in every language. The Dart extractor writes a call of an
// instance member whose class has one candidate as a static call that carries closed_world; it is "interface" in the output, as
// the call through an interface with one implementation is in Go (TestGraphCallsGo). A static call without it stays "static".
func TestGraphCallsKindOfDartSingleCandidate(t *testing.T) {
	t.Parallel()
	pos := func(line int) string {
		return `{"file":"lib/a.dart","offset":` + itoa(line) + `,"line":` + itoa(line) + `,"col":3}`
	}
	fn := func(id string, line int, calls ...string) string {
		instrs := ""
		for i, c := range calls {
			if i > 0 {
				instrs += ","
			}
			instrs += `{"op":"call","dsts":[0],"pos":` + pos(line+i) + `,"callee":` + c + `}`
		}
		return `{"kind":"func","func":{"id":"` + id + `","locals":[{"class":"other"}],"blocks":[{"id":0,"instrs":[` + instrs + `],"term":{"kind":"return"}}],"roots":[0],"pos":` + pos(line) + `,"exported":true,"symbol":"` + id + `"}}`
	}
	stream := `{"schema_version":"rivus.ir/12"}` + "\n" +
		fn("p:a/a.dart#S.run", 1) + "\n" +
		fn("p:a/a.dart#f", 2) + "\n" +
		fn("p:a/a.dart#main", 10,
			`{"kind":"static","func":"p:a/a.dart#S.run","symbol":"p:a/a.dart#S.run","recv":true,"closed_world":true}`,
			`{"kind":"static","func":"p:a/a.dart#f","symbol":"p:a/a.dart#f"}`) + "\n"
	dir := t.TempDir()
	irFile := filepath.Join(dir, "p.jsonl")
	if err := os.WriteFile(irFile, []byte(stream), 0o644); err != nil {
		t.Fatal(err)
	}
	rules := modelAndRules(t, `model: test/calls_kind
language: go
labels:
  used_as: [{name: test/sink.test, means: a sink of test}]
entries:
- function: p:a/a.dart#nothing
  value_from: [{at: result, label: http.request}]
- function: p:a/a.dart#nosink
  used_as: [{at: args, label: test/sink.test}]
`, `rules:
- rule: test
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.test}]}]
`)
	db := filepath.Join(dir, "g.db")
	runIn(t, binary, dir, nil, append([]string{"index", "-ir", irFile, "-no-project-rules", "-db", db}, rules...)...)
	out := runIn(t, binary, dir, nil, "graph", "calls", "-db", db)
	want := map[string]string{"lib/a.dart:10:3": "interface", "lib/a.dart:11:3": "static"}
	for _, l := range parseCalls(t, out) {
		if k, ok := want[l.Site]; ok {
			if l.Kind != k || l.Candidates != 1 || l.Callee == nil {
				t.Errorf("%s: kind %q candidates %d callee %v, want kind %q with one candidate\n%s", l.Site, l.Kind, l.Candidates, l.Callee, k, out)
			}
			delete(want, l.Site)
		}
	}
	if len(want) > 0 {
		t.Errorf("calls not found: %v\n%s", want, out)
	}
}
