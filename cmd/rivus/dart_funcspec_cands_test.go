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

// A generic function that N callers each give another function (a tear-off of a decoder and one of a handler) calls
// the function values it was given, and valuecalls lists the N functions of every caller as the candidates of each call
// (KI-51). The analysis of it with the function values one caller gave (funcspec.go) applies the summaries of the
// functions that caller gave and not the other N-1: the number of summaries applied there grows with N, not with N², and a
// handler's source no longer reaches the sink of another handler's function.
func TestDartFuncSpecCandidates(t *testing.T) {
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
	type result struct {
		findings [][2]string // source function, sink function
		applies  int
	}
	run := func(n int) result {
		dir := t.TempDir()
		write := func(name, text string) {
			if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		write("pubspec.yaml", "name: fsc\npublish_to: none\nenvironment:\n  sdk: ^3.10.0\n")
		rules := modelAndRules(t, `model: test/dart_funcspec_cands
language: dart
labels:
  used_as: [{name: test/sink.cmd, means: a sink of cmd}]
entries:
- function: package:fsc/lib.dart#source
  value_from: [{at: result, label: http.request}]
- function: package:fsc/lib.dart#sink
  used_as: [{at: arg0, label: test/sink.cmd}]
`, `rules:
- rule: cmd
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.cmd}]}]
`)
		var b strings.Builder
		b.WriteString(`String source() => 'x';
void sink(Object o) {}
class Step<I, O> {
  final O Function(I) f;
  Step(this.f);
  O run(I i) => f(i);
}
O processRequest<I, O>(String request, {required I Function(String) decode, required O Function(I) transform}) {
  final i = decode(request);
  final s = Step<I, O>(transform);
  transform(i);
  return s.run(i);
}
`)
		for k := 0; k < n; k++ {
			fmt.Fprintf(&b, "class Msg%d { final String v; Msg%d(this.v); static Msg%d fromJson(String s) => Msg%d(s); }\n", k, k, k, k)
			fmt.Fprintf(&b, "String m%d(Msg%d m) { sink(m.v); return m.v; }\n", k, k)
			fmt.Fprintf(&b, "String h%d() => processRequest<Msg%d, String>(source(), decode: Msg%d.fromJson, transform: m%d);\n", k, k, k, k)
		}
		write("lib/lib.dart", b.String())
		get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get")...)
		get.Dir = dir
		if out, err := get.CombinedOutput(); err != nil {
			t.Fatalf("dart pub get: %v\n%s", err, out)
		}
		cmd := exec.Command(binary, append(append([]string{"analyze", "-workers", "2"}, rules...), "./...")...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("analyze: %v", err)
		}
		var r struct {
			Findings []struct {
				Source struct{ Func string } `json:"source"`
				Sink   struct{ Func string } `json:"sink"`
			} `json:"findings"`
			Stats struct {
				SpecValueApplies int `json:"spec_value_applies"`
			} `json:"stats"`
		}
		if err := json.Unmarshal(out, &r); err != nil {
			t.Fatal(err)
		}
		res := result{applies: r.Stats.SpecValueApplies}
		short := func(f string) string { return strings.SplitN(f[strings.LastIndex(f, "#")+1:], "$", 2)[0] }
		for _, f := range r.Findings {
			res.findings = append(res.findings, [2]string{short(f.Source.Func), short(f.Sink.Func)})
		}
		return res
	}
	var small, large result
	for _, n := range []int{4, 16} {
		res := run(n)
		for _, f := range res.findings {
			if f[0][1:] != f[1][1:] {
				t.Errorf("N=%d: the source of %s reaches the sink of %s, which it does not call", n, f[0], f[1])
			}
		}
		if n == 4 {
			small = res
		} else {
			large = res
		}
	}
	if small.applies == 0 {
		t.Fatal("no summary was applied in an analysis with function values given: the shape no longer reaches funcspec.go")
	}
	// 4 times the callers, 4 times the work (a square would be 16 times)
	if large.applies > 5*small.applies {
		t.Errorf("summaries applied in the analyses with function values given: %d for 4 callers, %d for 16: not linear", small.applies, large.applies)
	}
	if len(large.findings) != 4*len(small.findings) {
		t.Errorf("findings: %d for 4 callers, %d for 16", len(small.findings), len(large.findings))
	}
}
