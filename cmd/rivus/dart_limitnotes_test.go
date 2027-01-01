package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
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

// maxSpecSeeds: a function is summarised again for up to 64 function values that one call gives it, and the call that
// gives more says so.
func TestDartLimitNoteSpecSeeds(t *testing.T) {
	t.Parallel()
	const head = `
typedef H = void Function(String);
class R {
  final List<H> hs = [];
  void add(H h) { hs.add(h); }
  void run(String v) { for (final h in hs) { h(v); } }
}
`
	// n function values in one list: one that sinks and n-1 that do nothing
	adds := func(n int) string { return "r.add((s) => sink(s)); " + strings.Repeat("r.add((s) {}); ", n-1) }
	direct := func(n int) string {
		return head + "void top() { final r = R(); " + adds(n) + "r.run(source()); }\n"
	}
	// n middlewares, each wrapping the next
	chain := func(n int) string {
		var decls, wraps strings.Builder
		for i := range n {
			fmt.Fprintf(&decls, "H m%d(H next) => (s) => next(s);\n", i)
			fmt.Fprintf(&wraps, "h = m%d(h); ", i)
		}
		return head + decls.String() + "class S { final H h; S(this.h); void run(String v) { h(v); } }\n" +
			"void top() { H h = (s) => sink(s); " + wraps.String() + "S(h).run(source()); }\n"
	}
	// drive is given half of them and adds the other half: the call that gives too many is inside the analysis of drive
	// with the function values that top gives it
	inner := func(n int) string {
		return head + "void drive(R r, String v) { " + strings.Repeat("r.add((s) {}); ", n) + "r.run(v); }\n" +
			"void top() { final r = R(); " + adds(n) + "drive(r, source()); }\n"
	}
	// the call of run also has more candidates than rivus keeps for its first parameter
	both := head + "void run(H f, R r, String v) { f(v); r.run(v); }\n"
	for i := range 40 {
		both += fmt.Sprintf("void c%d() => run((s) {}, R(), 'a');\n", i)
	}
	both += "void top() { final r = R(); " + adds(70) + "run((s) {}, r, source()); }\n"

	const prefix = "func_value_limit: "
	// at is the function of the call that says it
	said := func(r limitReport, at, start string) bool {
		for _, u := range r.Uncertainties {
			if u.Kind == "depth_limit" && strings.HasPrefix(u.Detail, start) && strings.HasSuffix(u.Func, "#"+at) {
				return true
			}
		}
		return false
	}
	for _, c := range []struct {
		name, src string
		at        string // "": no note
		found     bool
	}{
		{"64 values", direct(64), "", true},
		{"65 values", direct(65), "top", false},
		{"3 middlewares", chain(3), "", true},
		{"70 middlewares", chain(70), "top", false},
		{"inner, under", inner(3), "", true},
		{"inner, over", inner(40), "drive", false},
		{"with candidate_limit", both, "top", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := dartLimitAnalyze(t, c.src, "-workers", "1")
			if got := dartFound(r, "top"); got != c.found {
				t.Errorf("found %v, want %v", got, c.found)
			}
			if c.at == "" {
				if r.noted("depth_limit", "", prefix) {
					t.Errorf("a note under the limit: %+v", r.Uncertainties)
				}
				return
			}
			if !said(r, c.at, prefix) {
				t.Errorf("no note in %s: %+v", c.at, r.Uncertainties)
			}
			if c.name == "with candidate_limit" && !said(r, c.at, "candidate_limit: what is passed") {
				t.Errorf("the note took the place of candidate_limit: %+v", r.Uncertainties)
			}
			if many := dartLimitAnalyze(t, c.src, "-workers", "4"); !reflect.DeepEqual(r.Uncertainties, many.Uncertainties) {
				t.Errorf("with 4 workers: %+v\nwith 1: %+v", many.Uncertainties, r.Uncertainties)
			}
		})
	}
}
