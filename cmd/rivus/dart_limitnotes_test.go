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

const dartLimitModel = `model: test/dart_limitnotes
language: dart
labels:
  used_as: [{name: test/sink.test, means: a sink of test}]
entries:
- function: package:limitnotes/lib.dart#source
  value_from: [{at: result, label: http.request}]
- function: package:limitnotes/lib.dart#sink
  used_as: [{at: args, label: test/sink.test}]
`

const dartLimitRules = `rules:
- rule: test
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.test}]}]
`

// dartLimitAnalyze runs analyze on a package of one lib/lib.dart, which declares source() and sink().
func dartLimitAnalyze(t *testing.T, src string, flags ...string) limitReport {
	t.Helper()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	extractor, err := filepath.Abs("../../extractor/dart")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write(t, filepath.Join(dir, "lib", "lib.dart"), "String source() => 'tainted';\nvoid sink(String s) {}\n"+src)
	write(t, filepath.Join(dir, "pubspec.yaml"), "name: limitnotes\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\n")
	rules := modelAndRules(t, dartLimitModel, dartLimitRules)
	words := strings.Fields(dart)
	get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get")...)
	get.Dir = dir
	if out, err := get.CombinedOutput(); err != nil {
		t.Fatalf("dart pub get: %v\n%s", err, out)
	}
	cmd := exec.Command(binary, append(append(append([]string{"analyze", "-lang", "dart"}, rules...), flags...), ".")...)
	cmd.Dir = dir
	cmd.Stdin = noInput()
	cmd.Env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
	out, err := cmd.Output()
	if err = notFailed(err); err != nil {
		t.Fatalf("analyze: %v", err)
	}
	var r limitReport
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return r
}

// dartFound says whether a finding's sink is in the top-level function named or in a function literal of it.
func dartFound(r limitReport, name string) bool {
	for _, f := range r.Findings {
		fn := f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]
		if fn == name || strings.HasPrefix(fn, name+"$") {
			return true
		}
	}
	return false
}

// maxSpecDepth: a function that calls a function value it was given is summarised again for the value that is passed,
// through a limited number of functions.
func TestDartLimitNoteSpecDepth(t *testing.T) {
	t.Parallel()
	r := dartLimitAnalyze(t, `
class H {
  final void Function(String) f;
  H(this.f);
}

void apply(H h, String x) => (h.f)(x);
void via1(H h, String x) => apply(h, x);
void via2(H h, String x) => via1(h, x);
void via3(H h, String x) => via2(h, x);
void via4(H h, String x) => via3(h, x);

void depth2F() {
  via2(H((s) => sink(s)), source());
}

void depth4F() {
  via4(H((s) => sink(s)), source());
}
`)
	if !dartFound(r, "depth2F") {
		t.Errorf("under the limit: no flow")
	}
	if dartFound(r, "depth4F") {
		t.Errorf("over the limit: the limit did not drop the flow")
	}
	if !r.noted("unresolved_callee", "", "which function it is is not known") {
		t.Errorf("no note: %+v", r.Uncertainties)
	}
}

// maxRounds (internal/valuecalls): the values that reach a function value called inside another one are looked for in a
// limited number of rounds.
func TestDartLimitNoteCandidateRounds(t *testing.T) {
	t.Parallel()
	r := dartLimitAnalyze(t, `
typedef T0 = void Function(String);
typedef T1 = void Function(T0);
typedef T2 = void Function(T1);
typedef T3 = void Function(T2);
typedef T4 = void Function(T3);

void via2(void Function(T2) outer, T2 c) => outer(c);
void via3(void Function(T3) outer, T3 c) => outer(c);

void under() {
  final q = source();
  final T0 v0 = (String s) => sink(s);
  final T1 v1 = (T0 k) => k(q);
  final T2 v2 = (T1 f) => f(v0);
  via2((T2 cc) => cc(v1), v2);
}

void over() {
  final q = source();
  final T0 v0 = (String s) => sink(s);
  final T1 v1 = (T0 k) => k(q);
  final T2 v2 = (T1 f) => f(v0);
  final T3 v3 = (T2 f) => f(v1);
  via3((T3 cc) => cc(v2), v3);
}
`)
	if !dartFound(r, "under") {
		t.Errorf("under the limit: no flow")
	}
	if dartFound(r, "over") {
		t.Errorf("over the limit: the limit did not drop the flow")
	}
	if !r.noted("unresolved_callee", "", "which function it is is not known") {
		t.Errorf("no note: %+v", r.Uncertainties)
	}
}

// maxSpecSeeds: a function is summarised again for up to 64 function values that one call gives it.
func TestDartLimitNoteSpecSeeds(t *testing.T) {
	t.Parallel()
	for _, n := range []int{64, 65} {
		var fields, params, args strings.Builder
		for i := range n {
			fmt.Fprintf(&fields, "  final void Function(String) f%d;\n", i)
			fmt.Fprintf(&params, "this.f%d, ", i)
			if i > 0 {
				args.WriteString(", (s) => nop(s)")
			}
		}
		r := dartLimitAnalyze(t, "void nop(String s) {}\nclass H {\n"+fields.String()+"  H("+params.String()+");\n}\n"+
			"void apply(H h, String x) => (h.f0)(x);\nvoid top() {\n  apply(H((s) => sink(s)"+args.String()+"), source());\n}\n")
		if n <= 64 {
			if !dartFound(r, "top") {
				t.Errorf("%d function values: no flow", n)
			}
			continue
		}
		if dartFound(r, "top") {
			t.Errorf("%d function values: the limit did not drop the flow", n)
		}
		if !r.noted("unresolved_callee", "", "which function it is is not known") {
			t.Errorf("%d function values: no note: %+v", n, r.Uncertainties)
		}
	}
}
