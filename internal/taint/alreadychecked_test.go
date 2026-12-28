package taint

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

const alreadyCheckedSrc = `package zz

type T struct{ Plain, Checked string }

type Req struct{ Q, None string }

type CReq struct{ Q, None string }

func In() string                  { return "" }
func InC() string                 { return "" }
func Fill(s *string)              {}
func FillC(s *string)             {}
func Each(f func(string))         {}
func EachC(f func(string))        {}
func Chk(s string) string         { return "" }
func Safe(s string)               {}
func Out(s string)                {}

func resultDirect()    { s := InC(); Safe(s); Out(s) }
func resultPassed()    { s := Chk(In()); Safe(s); Out(s) }
func filledDirect()    { var s string; FillC(&s); Safe(s); Out(s) }
func filledPassed()    { var s string; Fill(&s); c := Chk(s); Safe(c); Out(c) }
func fieldDirect(t T)  { Safe(t.Checked); Out(t.Checked) }
func fieldPassed(t T)  { s := Chk(t.Plain); Safe(s); Out(s) }
func callbackDirect()  { EachC(func(s string) { Safe(s); Out(s) }) }
func callbackPassed()  { Each(func(s string) { c := Chk(s); Safe(c); Out(c) }) }
func ParamDirect(s string) { Safe(s); Out(s) }
func ParamPassed(s string) { c := Chk(s); Safe(c); Out(c) }
func typeDirect(r CReq)    { Safe(r.Q); Out(r.Q) }
func typePassed(r Req)     { s := Chk(r.Q); Safe(s); Out(s) }

// a checked value beside one that is not checked: the finding stays
func joinedUnchecked()   { Safe(InC() + In()) }
func variableUnchecked(b bool) {
	s := InC()
	if b {
		s = In()
	}
	Safe(s)
}

// a string beside two requests, one of whose types says it is checked and one does not: the finding stays
func siblingBoth(a CReq, b Req, s string) { Safe(s) }
func siblingChecked(a CReq, s string)      { Safe(s); Out(s) }

// a function result that another model makes a source too, without the check
func twoModels() { Safe(Both()) }
func Both() string { return "" }

// a check that only a source gives, then, inside a function of the project, a function that adds two others
func thenTwo()               { s := wrapTwo(InY()); Safe(s); Out(s) }
func wrapTwo(s string) string { return Two(s) }
func Two(s string) string     { return "" }
func InY() string             { return "" }

// a field that is said to be no source stays one whether or not the type's value is checked
func noneDirect(r CReq) { Out(r.None) }
func nonePassed(r Req)  { Out(r.None) }

// a call that fills two arguments, of which the rule of one says it is checked: the other rule takes nothing from it
func twoFirst()  { var a, b string; Two2(&a, &b); Safe(a) }
func twoSecond() { var a, b string; Two2(&a, &b); Safe(b) }

// the same argument made a source by another model too, without the check
func twoExtended() { var a, b string; Two3(&a, &b); Safe(a) }

func Two2(a, b *string) {}
func Two3(a, b *string) {}

// hidden from every rule
func everyRule() { Out(Every()) }
func Every() string { return "" }
`

const alreadyCheckedModel = `model: a/b
language: go
labels:
  checks: [{name: a/check.x, means: x}, {name: a/check.y, means: y}, {name: a/check.z, means: z}]
entries:
- function: zz.Chk
  moves: [{from: arg0, to: result0}]
  adds_check: [{label: a/check.x, at: result0}]
- function: zz.Two
  moves: [{from: arg0, to: result0}]
  adds_check: [{label: a/check.x, at: result0}, {label: a/check.z, at: result0}]
- function: zz.InY
  value_from: [{label: http.request, at: result0, already_checked: [{label: a/check.y, guaranteed_by: g}]}]
- function: zz.Two2
  value_from:
    - {label: http.request, at: arg0, already_checked: [{label: a/check.x, guaranteed_by: g}]}
    - {label: http.request, at: arg1}
- function: zz.Two3
  value_from:
    - {label: http.request, at: arg0, already_checked: [{label: a/check.x, guaranteed_by: g}]}
    - {label: http.request, at: arg1}
- field: zz.CReq.None
  value_from: none
- field: zz.Req.None
  value_from: none
- function: zz.Safe
  used_as: [{label: sql.statement, at: arg0}]
- function: zz.Out
  used_as: [{label: file.path, at: arg0}]
- function: zz.In
  value_from: [{label: http.request, at: result0}]
- function: zz.InC
  value_from: [{label: http.request, at: result0, already_checked: [{label: a/check.x, guaranteed_by: g}]}]
- function: zz.Fill
  value_from: [{label: http.request, at: arg0}]
- function: zz.FillC
  value_from: [{label: http.request, at: arg0, already_checked: [{label: a/check.x, guaranteed_by: g}]}]
- field: zz.T.Plain
  value_from: [{label: http.request}]
- field: zz.T.Checked
  value_from: [{label: http.request, already_checked: [{label: a/check.x, guaranteed_by: g}]}]
- function: zz.Each
  callbacks: [{function_at: arg0, value_from: [{label: http.request, at: arg0}]}]
- function: zz.EachC
  callbacks: [{function_at: arg0, value_from: [{label: http.request, at: arg0, already_checked: [{label: a/check.x, guaranteed_by: g}]}]}]
- function: zz.ParamDirect
  value_from: [{label: http.request, at: arg0, as: parameter, already_checked: [{label: a/check.x, guaranteed_by: g}]}]
- function: zz.ParamPassed
  value_from: [{label: http.request, at: arg0, as: parameter}]
- type: zz.CReq
  value_from: [{label: http.request, as: parameter, siblings: true, already_checked: [{label: a/check.x, guaranteed_by: g}]}]
- type: zz.Req
  value_from: [{label: http.request, as: parameter, siblings: true}]
- function: zz.Both
  value_from: [{label: http.request, at: result0, already_checked: [{label: a/check.x, guaranteed_by: g}]}]
- function: zz.Every
  value_from: [{label: http.request, at: result0, already_checked: [{label: checked.for_every_rule, guaranteed_by: g}]}]
`

const alreadyCheckedOther = `model: c/d
language: go
entries:
- extend: zz.Two3
  add:
    value_from: [{label: http.request, at: arg0}]
- extend: zz.Both
  add:
    value_from: [{label: http.request, at: result0}]
`

const alreadyCheckedRules = `rules:
- rule: sql_injection
  pairs: [{pair: input, value_from: {any_except: [file.content]}, used_as: [{label: sql.statement}]}]
  not_reported_when_checked: [a/check.x, a/check.z]
- rule: path_traversal
  pairs: [{pair: input, value_from: {any_except: [file.content]}, used_as: [{label: file.path}]}]
`

// A source that says its value is checked from the start gives what a source and then the function that adds the check
// give: the rule that names the check has nothing, the rule that does not has its finding. Where another value or
// another model has no check, the finding stays.
func TestAlreadyCheckedIsAsAChecked(t *testing.T) {
	rules := model.Merge(layeredSets(t, map[string]string{"m.yaml": alreadyCheckedModel, "other.yaml": alreadyCheckedOther, "r.yaml": alreadyCheckedRules})...)
	if err := rules.Validate(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for name, data := range map[string]string{"go.mod": "module zz\n\ngo 1.27\n", "zz.go": alreadyCheckedSrc} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	l := loadIR(t, dir, "./...")
	res := l.engine(l.sites(rules), rules, DefaultOptions()).Run()
	found := map[string]bool{}
	for _, f := range res.Findings {
		fn := f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]
		if strings.HasPrefix(f.Sink.Func, "zz.callback") {
			fn = strings.Split(strings.TrimPrefix(f.Sink.Func, "zz."), "$")[0]
		}
		found[fn+" "+f.Category] = true
	}
	var want []string
	for _, place := range []string{"result", "filled", "field", "callback", "Param", "type"} {
		for _, how := range []string{"Direct", "Passed"} {
			want = append(want, place+how+" path_traversal")
		}
	}
	want = append(want, "joinedUnchecked sql_injection", "variableUnchecked sql_injection", "twoModels sql_injection",
		"siblingBoth sql_injection", "siblingChecked path_traversal",
		"thenTwo path_traversal",
		"twoSecond sql_injection", "twoExtended sql_injection")
	slices.Sort(want)
	var got []string
	for k := range found {
		got = append(got, k)
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("findings:\n got %q\nwant %q", got, want)
	}

	// The findings and the flows that already_checked took away are together what there is with nothing said of the
	// values, wherever a source gives one. A flow is a source place and a sink place: with the checks, one place can be
	// two sites.
	flow := func(src, sink SiteRef) string {
		return fmt.Sprintf("%s:%d > %s", src.Func, src.Position.Offset, sink.ID)
	}
	var with, without []string
	for _, f := range res.Findings {
		with = append(with, flow(f.Source, f.Sink))
	}
	if len(res.CheckedFlows) == 0 {
		t.Fatal("no flow is taken away")
	}
	for _, f := range res.CheckedFlows {
		with = append(with, flow(f.Source, f.Sink))
		if len(f.Checks) == 0 {
			t.Errorf("a flow with no check: %s to %s", f.Source.Func, f.Sink.Func)
		}
	}
	for _, rows := range [][]model.Source{rules.ParamTypes} {
		for i := range rows {
			rows[i].Checked, rows[i].Guarantees = nil, nil
		}
	}
	for _, m := range []map[string][]model.Source{rules.CallSources, rules.ParamFuncs, rules.CallbackParams, rules.Fields} {
		for _, rows := range m {
			for i := range rows {
				rows[i].Checked, rows[i].Guarantees = nil, nil
			}
		}
	}
	l = loadIR(t, dir, "./...")
	for _, f := range l.engine(l.sites(rules), rules, DefaultOptions()).Run().Findings {
		without = append(without, flow(f.Source, f.Sink))
	}
	slices.Sort(with)
	slices.Sort(without)
	if !slices.Equal(with, without) {
		t.Errorf("findings and checked flows:\n got %q\nwant %q", with, without)
	}
}

// A label that only the check of a source gives is one the rules name, so that a table of checks does not treat its
// values as those of a label that nothing names.
func TestAlreadyCheckedLabelIsNamed(t *testing.T) {
	rules := model.Merge(&model.RuleSet{Sources: []model.Source{{Kind: model.KindCallResult, Symbol: "a.F", Labels: []string{"o"},
		Checked: map[string]model.Sanitizer{"o": {Drops: []string{"o"}, Adds: []string{"c"}}}}}})
	for label, want := range map[string]bool{"o": true, "c": true, "other": false} {
		if got := namedLabel(rules, label); got != want {
			t.Errorf("namedLabel(%q) = %t, want %t", label, got, want)
		}
	}
}
