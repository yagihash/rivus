package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A function that only calls a function value it was given writes it nowhere: an object that the argument may be as well
// does not come to hold it, in a plain call or through closures of two functions that call each other. A function that
// keeps the value, in whatever way, still does, and a call made later through the place it was kept is followed
// (funcseed.go).
func TestDartFuncGivenIsNotWritten(t *testing.T) {
	t.Parallel()
	extractor := scaleHeavyDartExtractor(t)
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("pubspec.yaml", "name: fs\npublish_to: none\nenvironment:\n  sdk: ^3.0.0\n")
	write(".dart_tool/package_config.json", `{"configVersion": 2, "packages": [{"name": "fs", "rootUri": "../", "packageUri": "lib/", "languageVersion": "3.0"}]}`)
	rules := modelAndRules(t, `model: test/dart_funcseed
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
	write("lib/lib.dart", `String source() => 'x';
void sink(Object o) {}
typedef H = void Function(String);
class Box {
  H? cb;
  H? other;
  final List<H> all = [];
}
void h(String s) { sink(s); }
void invoke(Box b, String s) {
  b.cb?.call(s);
  for (final f in b.all) { f(s); }
}

// The value is only called.
void callIt(Box b) { b.cb?.call(''); }
void calledOnly(bool p) {
  final a = Box()..cb = h;
  final b = Box();
  callIt(p ? a : b);
  b.cb?.call(source());
}
void each(H g) { g(''); }
void ping(Box c, int n) {
  c.cb?.call('');
  if (n > 0) each((x) => pong(c, n - 1));
}
void pong(Box c, int n) { each((x) => ping(c, n)); }
void calledInRing(bool p) {
  final a = Box()..cb = h;
  final b = Box();
  ping(p ? a : b, 3);
  b.cb?.call(source());
}

// The value is kept, and called later.
void inBranch(Box b, H f, bool p) {
  if (p) b.cb = f;
  f('');
}
void keptInBranch(bool p) {
  final b = Box();
  inBranch(b, h, p);
  invoke(b, source());
}
void inner(Box b, H f) {
  b.cb = f;
  f('');
}
void outer(Box b, H f) { inner(b, f); }
void keptTwoCallsDown() {
  final b = Box();
  outer(b, h);
  invoke(b, source());
}
void inList(Box b, H f) {
  b.all.add(f);
  f('');
}
void keptInList() {
  final b = Box();
  inList(b, h);
  invoke(b, source());
}
void ringCalls(Box b, H f, int n) {
  f('');
  if (n > 0) ringKeeps(b, f, n - 1);
}
void ringKeeps(Box b, H f, int n) {
  b.cb = f;
  ringCalls(b, f, n);
}
void keptInRing() {
  final b = Box();
  ringCalls(b, h, 3);
  invoke(b, source());
}
void move(Box b) {
  b.cb?.call('');
  b.other = b.cb;
}
void keptInAnotherField() {
  final b = Box()..cb = h;
  move(b);
  b.other?.call(source());
}
// The function stores a function of its own, which one of the objects that were given holds already: the other one
// comes to hold it only through the store.
void keep(Box b) {
  b.cb?.call('');
  b.cb = h;
}
void keptWhereOneHadIt(bool p) {
  final a = Box()..cb = h;
  final b = Box();
  keep(p ? a : b);
  b.cb?.call(source());
}
`)
	cmd := exec.Command(binary, append(append([]string{"analyze", "-no-deps", "-lang", "dart"}, rules...), "./...")...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+extractor)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("analyze: %v", err)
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
	for _, want := range []string{"keptInBranch", "keptTwoCallsDown", "keptInList", "keptInRing", "keptInAnotherField", "keptWhereOneHadIt"} {
		if !found[want] {
			t.Errorf("no finding from %s (have %v)", want, found)
		}
	}
	for _, not := range []string{"calledOnly", "calledInRing"} {
		if found[not] {
			t.Errorf("finding from %s: the value was only called", not)
		}
	}
}
