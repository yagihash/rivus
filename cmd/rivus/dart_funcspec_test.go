package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A function that calls a function value it reads from what it was given (a field of the object, an element of the list,
// a tear-off that wraps another) is analysed with the function values the caller's argument holds (funcspec.go): the flow
// through the called function is followed, whichever function holds the call. The cell is told by its root as before: the
// functions put in one object are not called through another. The result is the same with one worker and with many.
func TestDartFuncSpec(t *testing.T) {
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
	write := func(name, text string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("pubspec.yaml", "name: fs\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\n")
	rules := modelAndRules(t, `model: test/dart_funcspec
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
	// more callers than any per-function limit could keep, each with a function value of its own
	var manyB strings.Builder
	for i := 0; i < 12; i++ {
		fmt.Fprintf(&manyB, "void many%d() { final b = Box((x) { sink(x + '%d'); }); b.run(source()); }\n", i, i)
	}
	many := manyB.String()
	write("lib/lib.dart", `String source() => 'x';
void sink(Object o) {}
typedef H = void Function(String);
class Box {
  final H f;
  Box(this.f);
  void run(String v) { f(v); }
}
void fieldCalled() { final b = Box((x) { sink(x); }); b.run(source()); }
void otherBox() { final b = Box((x) { sink(x); }); final c = Box((x) {}); c.run(source()); }
class Outer {
  final Box box;
  Outer(this.box);
  void go(String v) { box.run(v); }
}
void twoDeep() { final o = Outer(Box((x) { sink(x); })); o.go(source()); }
void each(List<H> fs, String v) { for (final f in fs) { f(v); } }
void listCalled() { each([(x) { sink(x); }], source()); }
class Guard {
  final H next;
  Guard(this.next);
  void call(String v) { next(v); }
}
H wrap(H n) => Guard(n).call;
void wrapped() { wrap(wrap((x) { sink(x); }))(source()); }
void wrappedQuiet() { wrap(wrap((x) {}))(source()); }
`+many)
	get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get")...)
	get.Dir = dir
	if out, err := get.CombinedOutput(); err != nil {
		t.Fatalf("dart pub get: %v\n%s", err, out)
	}
	run := func(workers string) []byte {
		cmd := exec.Command(binary, append(append([]string{"analyze", "-workers", workers}, rules...), "./...")...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("analyze: %v", err)
		}
		return out
	}
	out := run("0")
	for _, w := range []string{"1", "8"} {
		if other := run(w); !sameReport(t, out, other) {
			t.Errorf("-workers %s gives another result than the default", w)
		}
	}
	var r struct {
		Findings []struct {
			Source struct{ Func string } `json:"source"`
		} `json:"findings"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, f := range r.Findings {
		found[f.Source.Func[strings.LastIndex(f.Source.Func, "#")+1:]] = true
	}
	for _, want := range []string{"fieldCalled", "twoDeep", "listCalled", "wrapped"} {
		if !found[want] {
			t.Errorf("no finding from %s (have %v)", want, found)
		}
	}
	for i := 0; i < 12; i++ {
		if !found[fmt.Sprintf("many%d", i)] {
			t.Errorf("no finding from many%d (have %v)", i, found)
		}
	}
	for _, not := range []string{"otherBox", "wrappedQuiet"} {
		if found[not] {
			t.Errorf("finding from %s: it must stay quiet", not)
		}
	}
}
