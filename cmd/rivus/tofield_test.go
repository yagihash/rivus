package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A field that the program or the type of the value does not have is written as the whole value, and the run says so. A
// check on a move into a field holds for what arrives there.
func TestFlowIntoAFieldNotes(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module zz\n\ngo 1.27\n")
	write(t, filepath.Join(dir, "main.go"), `package main

type Res struct{ URL, Other string }
type Server struct{ Addr string }

func Get() string            { return "" }
func Out(s string)           {}
func Make(v string) Res      { return Res{} }
func Fill(v string, r *Res)  {}
func Wash(v string, r *Res)  { r.Other = v }

func result() { Out(Make(Get()).Other) }
func argument() {
	var r Res
	Fill(Get(), &r)
	Out(r.Other)
}

func washed() {
	var r Res
	Wash(Get(), &r)
	Out(r.Other)
}

func main() { var r Res; var s Server; r.URL, r.Other, s.Addr = "", "", "" }
`)
	const head = `model: t/fields
language: go
entries:
- function: zz.Get
  value_from: [{label: http.request, at: result}]
- function: zz.Out
  used_as: [{label: t/sink.test, at: arg0}]
`
	const rules = `rules:
- rule: test
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: t/sink.test}]}]
`
	const labels = "labels:\n  used_as: [{name: t/sink.test, means: a sink of test}]\n"
	run := func(t *testing.T, result, argument string) (fromFieldRun, []string) {
		moves := "- function: zz.Make\n  moves: [{from: arg0, to: " + result + "}]\n" +
			"- function: zz.Fill\n  moves: [{from: arg0, to: " + argument + "}]\n"
		return fromFieldAnalyze(t, dir, nil, append(modelAndRules(t, head+moves+labels, rules), "./...")...)
	}
	unresolved := func(r fromFieldRun, detail string) bool {
		return slices.ContainsFunc(r.Uncertainties, func(u struct{ Kind, Detail string }) bool {
			return u.Kind == "field_unresolved" && strings.Contains(u.Detail, detail)
		})
	}
	r, found := run(t, "result.URL", "arg1.URL")
	if !slices.Equal(found, []string{"washed"}) || unresolved(r, "") {
		t.Errorf("a field beside the one read: findings in %q, uncertainties %+v", found, r.Uncertainties)
	}
	r, found = run(t, "result.Ulr", "arg1.Ulr")
	if want := []string{"argument", "result", "washed"}; !slices.Equal(found, want) || !unresolved(r, "no field the program has (Ulr)") {
		t.Errorf("unknown field: findings in %q, want %q; uncertainties %+v", found, want, r.Uncertainties)
	}
	r, found = run(t, "result.Addr", "arg1.Addr")
	if want := []string{"argument", "result", "washed"}; !slices.Equal(found, want) || !unresolved(r, "declares no field Addr") {
		t.Errorf("a field of another type: findings in %q, want %q; uncertainties %+v", found, want, r.Uncertainties)
	}
	moves := "- function: zz.Make\n  moves: [{from: arg0, to: result.Other}]\n  adds_check: [{label: checked.for_every_rule, at: result}]\n"
	if _, found := fromFieldAnalyze(t, dir, nil, append(modelAndRules(t, head+moves+labels, rules), "./...")...); !slices.Equal(found, []string{"washed"}) {
		t.Errorf("a check on a flow into a field: findings in %q", found)
	}
	// the check is on the field alone, so what the body writes beside it is reported; with a name that is not there it says
	// nothing of the whole value either
	for _, field := range []string{"URL", "Ulr"} {
		moves = "- function: zz.Wash\n  moves: [{from: arg0, to: arg1." + field + "}]\n  adds_check: [{label: checked.for_every_rule, at: arg1}]\n"
		if _, found := fromFieldAnalyze(t, dir, nil, append(modelAndRules(t, head+moves+labels, rules), "./...")...); !slices.Contains(found, "washed") {
			t.Errorf("a check into arg1.%s: findings in %q, want washed", field, found)
		}
	}
}

// The Go cases of testdata/go/cases/tofield, in Dart (the output of the real Dart extractor).
func TestDartFlowIntoAField(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dartFieldCases(t, dart, "tofield")
}
