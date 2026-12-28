package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// fromFieldRun is the part of the result of analyze that the tests of `from: arg0.Field` read.
type fromFieldRun struct {
	Findings []struct {
		Sink struct{ Func string } `json:"sink"`
	} `json:"findings"`
	Uncertainties []struct{ Kind, Detail string } `json:"uncertainties"`
	Summary       struct {
		ModelStops []struct{ Symbol string } `json:"model_stops"`
	} `json:"summary"`
}

func fromFieldAnalyze(t *testing.T, dir string, env []string, args ...string) (r fromFieldRun, found []string) {
	t.Helper()
	out := runIn(t, binary, dir, env, append([]string{"analyze"}, args...)...)
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatal(err)
	}
	for _, f := range r.Findings {
		found = append(found, f.Sink.Func[strings.LastIndexAny(f.Sink.Func, "#.")+1:])
	}
	slices.Sort(found)
	return r, slices.Compact(found)
}

// A field that the program does not have is read as the whole value, and the run says so. numeric_moves and a check go
// with a flow from a field as with any other.
func TestFlowFromAFieldNotes(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module zz\n\ngo 1.27\n")
	write(t, filepath.Join(dir, "main.go"), `package main

type Req struct{ URL, Other string; F, G int; In Inner }
type Inner struct{ URL string }
type Server struct{ Addr string }

func Get() string          { return "" }
func GetN() int            { return 0 }
func Out(s string)         {}
func OutN(n int)           {}
func URLOf(r Req) string   { return "" }
func Num(r Req) int        { return 0 }

func unknown() { Out(URLOf(Req{Other: Get()})) }
func number()  { OutN(Num(Req{F: GetN()})) }
func beside()  { OutN(Num(Req{G: GetN()})) }

func main() { var r Req; var s Server; r.URL, r.Other, r.In.URL, s.Addr = "", "", "", "" }
`)
	const head = `model: t/fields
language: go
entries:
- function: zz.Get
  value_from: [{label: http.request, at: result}]
- function: zz.GetN
  value_from: [{label: http.request, at: result}]
- function: zz.Out
  used_as: [{label: t/sink.test, at: arg0}]
- function: zz.OutN
  used_as: [{label: t/sink.test, at: arg0}]
- function: zz.Num
  moves: none
  numeric_moves: [{from: arg0.F, to: result}]
- function: zz.URLOf
`
	const rules = `rules:
- rule: test
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: t/sink.test}]}]
`
	const labels = "labels:\n  used_as: [{name: t/sink.test, means: a sink of test}]\n"
	run := func(t *testing.T, moves string, flags ...string) (fromFieldRun, []string) {
		return fromFieldAnalyze(t, dir, nil, append(append(modelAndRules(t, head+moves+labels, rules), flags...), "./...")...)
	}
	r, found := run(t, "  moves: [{from: arg0.Ulr, to: result}]\n", "-numeric-taint")
	if want := []string{"number", "unknown"}; !slices.Equal(found, want) {
		t.Errorf("unknown field: findings in %q, want %q", found, want)
	}
	if !slices.ContainsFunc(r.Uncertainties, func(u struct{ Kind, Detail string }) bool {
		return u.Kind == "field_unresolved" && strings.Contains(u.Detail, "Ulr")
	}) {
		t.Errorf("no field_unresolved for Ulr: %+v", r.Uncertainties)
	}
	// a name that only another type has, also below a field: nothing could be told apart, so the value is read whole
	for _, name := range []string{"Addr", "In.Addr"} {
		r, found = run(t, "  moves: [{from: arg0."+name+", to: result}]\n")
		if !slices.Equal(found, []string{"unknown"}) || !slices.ContainsFunc(r.Uncertainties, func(u struct{ Kind, Detail string }) bool {
			return u.Kind == "field_unresolved" && strings.Contains(u.Detail, "declares no field Addr")
		}) {
			t.Errorf("%s: findings in %q, uncertainties %+v", name, found, r.Uncertainties)
		}
	}
	// what the fields beside the one read hold is stopped by the model, and the run records it; what moves is not recorded
	stopped := func(r fromFieldRun) bool {
		return slices.ContainsFunc(r.Summary.ModelStops, func(m struct{ Symbol string }) bool { return m.Symbol == "zz.URLOf" })
	}
	r, found = run(t, "  moves: [{from: arg0.Other, to: result}]\n")
	if !slices.Equal(found, []string{"unknown"}) || stopped(r) {
		t.Errorf("findings in %q, want unknown alone and nothing stopped: %+v", found, r.Summary.ModelStops)
	}
	r, found = run(t, "  moves: [{from: arg0.URL, to: result}]\n")
	if len(found) > 0 || !stopped(r) {
		t.Errorf("taint beside the field read: findings in %q, stops %+v", found, r.Summary.ModelStops)
	}
	if _, found := run(t, "  moves: [{from: arg0.Other, to: result}]\n  adds_check: [{label: checked.for_every_rule, at: result}]\n"); len(found) > 0 {
		t.Errorf("a check on the flow from a field: findings in %q", found)
	}
}

// The Go cases of testdata/go/cases/fromfield, in Dart (the output of the real Dart extractor).
func TestDartFlowFromAField(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dartFieldCases(t, dart, "fromfield")
}

// dartFieldCases runs the Dart fixture testdata/dart/cases/name, whose functions named want... have a finding and no
// others do.
func dartFieldCases(t *testing.T, dart, name string) {
	t.Helper()
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", name))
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
	src, err := os.ReadFile(filepath.Join(dir, "lib", "lib.dart"))
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, line := range strings.Split(string(src), "\n") {
		if rest, ok := strings.CutPrefix(line, "void want"); ok {
			name, _, _ := strings.Cut(rest, "(")
			want = append(want, "want"+name)
		}
	}
	slices.Sort(want)
	env := []string{"RIVUS_DART_EXTRACTOR=" + dart + " run " + filepath.Join(extractor, "bin", "rivus_dart.dart")}
	_, found := fromFieldAnalyze(t, dir, env, "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./...")
	if len(want) == 0 || !slices.Equal(found, want) {
		t.Errorf("findings in %q, want %q", found, want)
	}
}
