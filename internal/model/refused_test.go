package model

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

// refusal is a set that Build refuses, with a part of the message.
type refusal struct {
	name string
	set  RuleSet
	want string
}

func checkRefused(t *testing.T, builtin bool, cases []refusal) {
	t.Helper()
	for _, c := range cases {
		if _, err := Build(c.set, "x", builtin); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", c.name, err, c.want)
		}
	}
}

// rowRefusal is what one of the checks of a row, which a reader of rows calls (rowchecks.go), answers, with a part of it.
type rowRefusal struct {
	name string
	err  error
	want string
}

func checkRows(t *testing.T, cases []rowRefusal) {
	t.Helper()
	for _, c := range cases {
		if c.err == nil || !strings.Contains(c.err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", c.name, c.err, c.want)
		}
	}
}

func checkNoError(t *testing.T, errs map[string]error) {
	t.Helper()
	for name, err := range errs {
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// why is what the error of a refused row of flows or calls says of its kind.
func why(k RefusalKind) string { return fmt.Sprintf("refused: kind %d,", k) }

func checkAccepted(t *testing.T, builtin bool, sets map[string]RuleSet) {
	t.Helper()
	for name, set := range sets {
		if _, err := Build(set, "x", builtin); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func sources(s ...Source) RuleSet           { return RuleSet{Sources: s} }
func sinks(s ...Sink) RuleSet               { return RuleSet{Sinks: s} }
func propagators(p ...Propagator) RuleSet   { return RuleSet{Propagators: p} }
func flows(f ...Flow) RuleSet               { return propagators(Propagator{Symbol: "a.F", Flows: f}) }
func verified(v ...VerifiedVersion) RuleSet { return RuleSet{VerifiedVersions: v} }

func TestRolesRefused(t *testing.T) {
	role := func(c RoleRow) error { return ValidateRole(c) }
	checkRows(t, []rowRefusal{
		{"unknown role", role(RoleRow{Symbol: "a#B.c", Role: "x"}), why(RefusedRole)},
		{"new without sync_arg", role(RoleRow{Symbol: "a#B.c", Role: RoleControllerNew}), why(RefusedRoleNeedsArg)},
		{"add with sync_arg", role(RoleRow{Symbol: "a#B.c", Role: RoleControllerAdd, SyncArg: "s"}), why(RefusedRoleTakesNoArg)},
	})
}

func TestMajorWildcardRefused(t *testing.T) {
	const bad = "x.org/v*x/pkg.F"
	checkRefused(t, false, []refusal{
		{"source", sources(Source{Symbol: bad}), "sources[0]: "},
		{"source type", sources(Source{Kind: KindParamType, Type: "x.org/v*x/pkg.T"}), "sources[0]: type: "},
		{"source field", sources(Source{Kind: KindField, Field: "x.org/v*x/pkg.T.B"}), "sources[0]: field: "},
		{"sink twice", sinks(Sink{Symbol: "x.org/m/v*/pkg/v*.F"}), "more than once"},
		{"sink partial", sinks(Sink{Symbol: bad}), "whole path element"},
		{"sanitizer", RuleSet{Sanitizers: []Sanitizer{{Symbol: bad}}}, "sanitizers[0]: "},
		{"propagator", propagators(Propagator{Symbol: bad}), "propagators[0]: "},
		// the rows after one that is right are judged too
		{"after a source", RuleSet{Sources: []Source{{Kind: KindField, Field: "a.T.f"}}, Sinks: []Sink{{Symbol: bad}}}, "sinks[0]: "},
		{"after a sink", RuleSet{Sinks: []Sink{{Symbol: "a.S"}, {Symbol: bad}}}, "sinks[1]: "},
		{"verified", verified(VerifiedVersion{Package: "x.org/m/v*/pkg/v*", Versions: ">=1.0.0", Checked: "2026-11-23"}), "more than once"},
	})
	checkAccepted(t, false, map[string]RuleSet{
		"one major": sinks(Sink{Symbol: "(x.org/m/v*/pkg.I).M"}),
	})
}

func TestFlowsRefused(t *testing.T) {
	f := func(from, to string, change func(*Flow)) error {
		fl := Flow{From: from, To: to}
		if change != nil {
			change(&fl)
		}
		return ValidateFlows([]Flow{fl}, "row")
	}
	keep := func(f *Flow) { f.KeepShape = true }
	alias := func(f *Flow) { f.Alias = true }
	same := func(f *Flow) { f.SameShape = true }
	bare := func(change func(*Flow)) func(*Flow) {
		return func(f *Flow) { f.Bare = true; change(f) }
	}
	through := func(f *Flow) { f.KeepShape, f.ThroughPointer = true, true }
	errs := func(how string) func(*Flow) { return func(f *Flow) { f.ErrorOperands = how } }
	checkRows(t, []rowRefusal{
		{"bad selector", f("nope", "result", nil), why(RefusedSource)},
		{"varargs with a leading zero", f("vararg01", "result", nil), why(RefusedSource)},
		{"negative vararg", f("vararg-1", "result", nil), why(RefusedSource)},
		{"varargs cell", f("varargs[]", "result", nil), why(RefusedSource)},
		{"varargs part", f("arg0", "varargs.value", nil), why(RefusedDest)},
		{"varargs alias", f("varargs", "result", alias), why(RefusedVarargKeys)},
		{"varargs keep_shape", f("varargs", "result", keep), why(RefusedVarargKeys)},
		{"varargs same_shape", f("arg0", "varargs", same), why(RefusedVarargKeys)},
		{"bare keep_shape", f("arg0", "result", bare(keep)), why(RefusedBareKeys)},
		{"bare alias", f("arg0", "result", bare(alias)), why(RefusedBareKeys)},
		{"bare same_shape", f("arg0", "result", bare(same)), why(RefusedBareKeys)},
		{"bare from a part", f("recv.value", "result", bare(func(*Flow) {})), why(RefusedBareKeys)},
		{"part keep_shape", f("arg0", "result.value", keep), why(RefusedShapeOfPart)},
		{"part alias", f("recv.value", "result", alias), why(RefusedShapeOfPart)},
		{"part same_shape", f("arg0.value", "result", same), why(RefusedShapeOfPart)},
		{"field of the result, alias", f("arg0", "result.0", alias), why(RefusedShapeToField)},
		{"field of the result, keep_shape", f("arg0", "result.0", keep), why(RefusedShapeToField)},
		{"named field of the result, alias", f("arg0", "result.URL", alias), why(RefusedShapeToField)},
		{"field of an argument, channel", f("arg0", "arg1.URL", func(f *Flow) { f.Channel = true }), why(RefusedShapeToField)},
		{"field of an argument, same_shape", f("arg0", "arg1.URL", same), why(RefusedSameShape)},
		{"through_pointer without keep_shape", f("arg0", "result", func(f *Flow) { f.ThroughPointer = true }), why(RefusedThroughPointerAlone)},
		{"through_pointer to an argument", f("arg0", "arg1", through), why(RefusedThroughPointerDest)},
		{"through_pointer to the receiver", f("arg0", "recv", through), why(RefusedThroughPointerDest)},
		{"through_pointer to all results", f("arg0", "results", through), why(RefusedThroughPointerDest)},
		{"error_operands value", f("args", "result", errs("text")), why(RefusedErrorOperands) + ` key "", value "text"`},
		{"error_operands from an argument", f("arg0", "result", errs("bare")), why(RefusedErrorOperandsSource)},
		{"error_operands from the receiver", f("recv", "result", errs("bare")), why(RefusedErrorOperandsSource)},
		{"error_operands parts without a part", f("args", "result", errs("parts")), why(RefusedErrorOperandsWithoutPart)},
		{"keep_shape to a cell", f("arg0", "arg1[]", keep), why(RefusedKeepShapeToCell)},
		{"alias to a cell of the result", f("arg0", "result[]", alias), why(RefusedAliasDest)},
		{"alias from a cell", f("recv[k]", "result", alias), why(RefusedAliasFromCell)},
		{"one shared field", ValidateSharedFields([]int{0}), why(RefusedSharedFieldsFew)},
		{"repeated shared field", ValidateSharedFields([]int{0, 0}), why(RefusedSharedField)},
		{"negative shared field", ValidateSharedFields([]int{0, -1}), why(RefusedSharedField)},
	})
	checkNoError(t, map[string]error{
		"bare":                  f("recv", "result", bare(func(*Flow) {})),
		"varargs to":            f("arg0", "varargs", nil),
		"vararg from":           f("vararg1", "result", nil),
		"varargs to vararg":     f("varargs", "vararg0", nil),
		"parts":                 f("recv.value", "result.value", nil),
		"a field of the result": f("arg0", "result.Some.0.1", nil),
		"through_pointer":       f("arg0", "result1", through),
		"error_operands bare":   f("args", "result", errs("bare")),
		"error_operands parts":  f("args", "result.wrapped", errs("parts")),
	})
}

// a cell is read from a flow source and written by a destination or a ret; a flow from a cell of one argument to the same
// cell of another (BTreeMap::append: `arg1[] -> arg0[]`) keeps both cells and both argument indices.
func TestCellSelectors(t *testing.T) {
	good := map[string]Selector{
		"recv[k]": {Kind: SelRecv, Cell: "[k]"},
		"recv[]":  {Kind: SelRecv, Cell: "[]"},
		"arg1[]":  {Kind: SelArg, Index: 1, Cell: "[]"},
		"recv":    {Kind: SelRecv},
	}
	for in, want := range good {
		if got, err := ParseSource(in); err != nil || got != want {
			t.Errorf("ParseSource(%q) = %+v, %v; want %+v", in, got, err, want)
		}
	}
	for _, in := range []string{"result[]", "args[]", "[]", "recv[x]"} {
		if _, err := ParseSource(in); err == nil {
			t.Errorf("ParseSource(%q) succeeded", in)
		}
	}
	for in, want := range map[string]Selector{"recv[]": {Kind: SelRecv, Cell: "[]"}, "arg0[k]": {Kind: SelArg, Cell: "[k]"}, "result[]": {Kind: SelResult, Cell: "[]"}, "result[k]": {Kind: SelResult, Cell: "[k]"}, "result1[]": {Kind: SelResult, Index: 1, Cell: "[]"}} {
		if got, err := ParseDest(in); err != nil || got != want {
			t.Errorf("ParseDest(%q) = %+v, %v; want %+v", in, got, err, want)
		}
	}
	for _, in := range []string{"results[]", "args[k]", "recv[x]", "result[x]"} {
		if _, err := ParseDest(in); err == nil {
			t.Errorf("ParseDest(%q) succeeded", in)
		}
	}
	rs := built(t, "t", flows(Flow{From: "arg1[k]", To: "arg0[k]"}, Flow{From: "arg1[]", To: "arg0[]"}))
	if fl := rs.Propagators[0].Flows; len(fl) != 2 || fl[0] != (Flow{From: "arg1[k]", To: "arg0[k]"}) || fl[1] != (Flow{From: "arg1[]", To: "arg0[]"}) {
		t.Errorf("flows = %+v", fl)
	}
}

func TestCallRowsRefused(t *testing.T) {
	neg := -1
	calls := func(c ...CallRow) error { return ValidateCalls(nil, c, "row") }
	body := func(change func(*Propagator)) error {
		p := Propagator{Symbol: "a.B", Flows: []Flow{{From: "recv", To: "result"}}, FlowsUnlessBody: true}
		change(&p)
		return p.CheckFlowsUnlessBody()
	}
	checkRows(t, []rowRefusal{
		{"no fn", calls(CallRow{With: WithList{"recv"}}), why(RefusedFnAndMethod)},
		{"fn is a result", calls(CallRow{Fn: "result0"}), why(RefusedPosition)},
		{"fn is all args", calls(CallRow{Fn: "args"}), why(RefusedPosition)},
		{"fn is a cell", calls(CallRow{Fn: "arg0[]"}), why(RefusedPosition)},
		{"bad with", calls(CallRow{Fn: "arg0", With: WithList{"nope"}}), why(RefusedPosition)},
		{"with is a result", calls(CallRow{Fn: "arg0", With: WithList{"result0"}}), why(RefusedPosition)},
		{"with none", calls(CallRow{Fn: "arg0", With: WithList{"none"}}), why(RefusedPosition) + ` key "with", value "none"`},
		{"bad ret", calls(CallRow{Fn: "arg0", With: WithList{"recv"}, Ret: "nope"}), why(RefusedPosition)},
		{"ret none", calls(CallRow{Fn: "arg0", With: WithList{"recv"}, Ret: "none"}), why(RefusedPosition) + ` key "ret", value "none"`},
		{"ret result[]", calls(CallRow{Fn: "arg0", With: WithList{"recv"}, Ret: "result[]"}), why(RefusedRetCell)},
		{"ret cell of a result", calls(CallRow{Fn: "arg0", With: WithList{"recv"}, Ret: "result0[]"}), why(RefusedRetCell)},
		{"ret cell of args", calls(CallRow{Fn: "arg0", With: WithList{"recv"}, Ret: "args[]"}), why(RefusedPosition)},
		{"ret cell, bad index", calls(CallRow{Fn: "arg0", With: WithList{"recv"}, Ret: "arg01[]"}), why(RefusedPosition)},
		{"ret without with", calls(CallRow{Fn: "arg0", Ret: "result0"}), why(RefusedRetWithoutFlow)},
		{"bad mode", calls(CallRow{Fn: "arg0", Mode: "later"}), why(RefusedMode)},
		{"negative params", calls(CallRow{Fn: "arg0", Params: &neg, With: WithList{"recv"}}), why(RefusedParams)},
		{"checked_by value", calls(CallRow{Fn: "arg0", CheckedBy: "harness"}), why(RefusedCheckedBy)},
		{"fn and method", calls(CallRow{Fn: "arg0", Method: "write"}), why(RefusedFnAndMethod)},
		{"method is not a name", calls(CallRow{Method: "a b"}), why(RefusedMethodName)},
		{"method with ret", calls(CallRow{Method: "write", With: WithList{"arg1"}, Ret: "result0"}), why(RefusedMethodRetOrMode)},
		{"method with mode", calls(CallRow{Method: "m", Mode: "go"}), why(RefusedMethodRetOrMode)},
		{"flows_unless_body with numeric_flows", body(func(p *Propagator) { p.NumericFlows = []Flow{{From: "arg0", To: "result"}} }), "bodies.read_anyway"},
		{"flows_unless_body with calls", body(func(p *Propagator) { p.Calls = []CallRow{{Fn: "arg0"}} }), "bodies.read_anyway"},
		{"flows_unless_body with pure", body(func(p *Propagator) { p.Pure, p.Flows = true, nil }), "bodies.read_anyway"},
		{"flows_unless_body with reorders", body(func(p *Propagator) { p.Reorders = true }), "bodies.read_anyway"},
		{"flows_unless_body with boundary", body(func(p *Propagator) { p.Boundary = "stored_data" }), "bodies.read_anyway"},
	})
	// the rows of one function that come from several items are judged together by Build
	cell := CallRow{Fn: "arg0", CheckedBy: CallsCheckedByCell}
	ofCalls := func(c ...CallRow) RuleSet { return propagators(Propagator{Symbol: "a.F", Calls: c}) }
	checkRefused(t, false, []refusal{
		{"checked_by on one row only", ofCalls(cell, CallRow{Fn: "arg1"}), "propagators[0].calls[1]: " + why(RefusedCheckedByDiffers)},
		{"checked_by on a later row only", ofCalls(CallRow{Fn: "arg1"}, cell), "propagators[0].calls[1]: " + why(RefusedCheckedByDiffers)},
		{"ret of mode call without with or flows", ofCalls(CallRow{Fn: "arg0", Mode: CallModeCall, Ret: "result0"}), why(RefusedRetWithoutFlow)},
		{"ret without with or flows", ofCalls(CallRow{Fn: "arg0", Ret: "result0"}), "propagators[0].calls[0]: " + why(RefusedRetWithoutFlow)},
		{"a second alias", flows(Flow{From: "arg0", To: "result", Alias: true}, Flow{From: "arg1", To: "result", Alias: true}), "propagators[0].flows[1]: " + why(RefusedSecondAlias)},
		{"a second alias of a sanitizer", RuleSet{Sanitizers: []Sanitizer{{Symbol: "a.F", Flows: []Flow{{From: "arg0", To: "result", Alias: true}, {From: "arg1", To: "result", Alias: true}}}}}, "sanitizers[0].flows[1]: " + why(RefusedSecondAlias)},
	})
	accepted := map[string]RuleSet{
		// a callback that runs on its own returns to nothing that has to carry it
		"ret of go":      ofCalls(CallRow{Fn: "arg0", Mode: CallModeGo, Ret: "result0"}),
		"ret of defer":   ofCalls(CallRow{Fn: "arg0", Mode: CallModeDefer, Ret: "result0"}),
		"ret with flows": propagators(Propagator{Symbol: "a.B", Flows: []Flow{{From: "recv", To: "result0"}}, Calls: []CallRow{{Fn: "arg0", Ret: "result0"}}}),
	}
	for _, ret := range []string{"recv[]", "recv[k]", "arg2[]", "arg1[k]"} {
		accepted["ret "+ret] = ofCalls(CallRow{Fn: "arg0", With: WithList{"recv"}, Ret: ret})
	}
	checkAccepted(t, false, accepted)

	rs := built(t, "t", propagators(Propagator{Symbol: "a.Subscribe", Calls: []CallRow{cell}}, Propagator{Symbol: "a.Once", Calls: []CallRow{{Fn: "arg0"}}}))
	if !rs.Propagators[0].CallsCheckedByCell() || rs.Propagators[1].CallsCheckedByCell() {
		t.Errorf("checked_by: %+v", rs.Propagators)
	}
}

// The two forms of `with`, which a model file's `with` is read by too.
func TestWithListForms(t *testing.T) {
	read := func(text string) (WithList, error) {
		var v struct {
			With WithList `yaml:"with"`
		}
		err := yaml.Unmarshal([]byte("with: "+text), &v)
		return v.With, err
	}
	for text, want := range map[string]string{
		"[{param: 1, from: recv}]":                         ",recv",
		"[{param: 0, from: arg1}, {param: 1, from: none}]": "arg1,",
		"[arg1, recv]": "arg1,recv",
	} {
		if got, err := read(text); err != nil || strings.Join(got, ",") != want {
			t.Errorf("%s: %q, %v; want %q", text, got, err, want)
		}
	}
	for _, bad := range []string{
		"[{param: 0, from: recv}, arg1]",
		"[{param: 0}]",
		"[{param: 0, from: recv}, {param: 0, from: arg1}]",
		"[{param: 0, from: recv, extra: 1}]",
		"[{param: -1, from: recv}]",
		"recv",
		// from is a position or none: a list or a mapping, and an empty value, were read as none
		"[{param: 0, from: [recv]}]",
		"[{param: 0, from: {a: b}}]",
		"[{param: 0, from: }]",
		`[{param: 0, from: ""}]`,
		// a parameter given twice is found also when the first gave none (it left "" in the list)
		"[{param: 0, from: none}, {param: 0, from: recv}]",
		"[{param: 0, from: none}, {param: 0, from: none}]",
	} {
		if _, err := read(bad); err == nil {
			t.Errorf("%s: want an error", bad)
		}
	}
}

func TestRunsRowsRefused(t *testing.T) {
	row := func(r RunsRow) error { return ValidateRuns(r) }
	x := []string{"x"}
	checkRows(t, []rowRefusal{
		{"unknown kind", row(RunsRow{Symbol: "a#B.c", Runs: "arg0"}), why(RefusedRunsKind)},
		{"unknown kind with trait", row(RunsRow{Symbol: "a::f", Runs: "bogus", Trait: "T", Method: "m"}), why(RefusedRunsKind)},
		{"type_impl without trait", row(RunsRow{Symbol: "a::f", Runs: RunsTypeImpl, Method: "m"}), why(RefusedRunsNeedsImpl)},
		{"type_impl with methods", row(RunsRow{Symbol: "a::f", Runs: RunsTypeImpl, Trait: "T", Method: "m", Methods: x}), why(RefusedRunsImplMethods)},
		{"held_closures without methods", row(RunsRow{Symbol: "a::T", Runs: RunsHeldClosures}), why(RefusedRunsNeedsMethods)},
		{"held_closures with trait", row(RunsRow{Symbol: "a::T", Runs: RunsHeldClosures, Methods: x, Trait: "T"}), why(RefusedRunsTraitMethod)},
		{"given_closures with at", row(RunsRow{Symbol: "a::T", Runs: RunsGivenClosures, Methods: x, At: "arg0"}), why(RefusedRunsRustPositions)},
		{"receiver with method", row(RunsRow{Symbol: "a#B.c", Runs: RunsReceiver, Method: "m"}), why(RefusedRunsTraitMethod)},
		{"operands without at", row(RunsRow{Symbol: "a.B", Runs: RunsOperands}), why(RefusedRunsAt)},
		{"at is not an argument", row(RunsRow{Symbol: "a.B", Runs: RunsOperands, At: "recv"}), why(RefusedRunsAt)},
		{"format is not an argument", row(RunsRow{Symbol: "a.B", Runs: RunsOperands, At: "arg0", Format: "x"}), why(RefusedRunsFormatPosition)},
		{"operands with methods", row(RunsRow{Symbol: "a.B", Runs: RunsOperands, At: "arg0", Methods: x}), why(RefusedRunsOperandsMethods)},
		{"chain without methods", row(RunsRow{Symbol: "a.B", Runs: RunsChain, At: "arg0"}), why(RefusedRunsNeedsMethods)},
		{"methods with format", row(RunsRow{Symbol: "a.B", Runs: RunsMethods, At: "arg0", Format: "arg1", Methods: x}), why(RefusedRunsFormat)},
		{"receiver with at", row(RunsRow{Symbol: "a.B", Runs: RunsReceiver, At: "arg0"}), why(RefusedRunsReceiverKeys)},
	})
	accepted := map[string]error{}
	for _, r := range []RunsRow{
		{Symbol: "fmt.Printf", Runs: RunsOperands, At: "arg1", Format: "arg0"},
		{Symbol: "errors.Is", Runs: RunsChain, At: "arg0", Methods: x},
		{Symbol: "sort.Sort", Runs: RunsMethods, At: "arg0", Methods: x},
		{Symbol: "std::mem::drop", Runs: RunsTypeImpl, Trait: "std::ops::Drop", Method: "drop"},
		{Symbol: "std::ops::FromResidual", Runs: RunsConvertsError, Methods: x, Trait: "std::convert::From", Method: "from"},
		{Symbol: "std::iter::Iterator", Runs: RunsHeldClosures, Methods: x},
		{Symbol: "std::iter::Iterator", Runs: RunsGivenClosures, Methods: x},
	} {
		accepted[r.Runs+" "+r.Symbol] = row(r)
	}
	checkNoError(t, accepted)
}

func TestVerifiedVersionsRefused(t *testing.T) {
	rec := func(versions, with, checked string) RuleSet {
		return verified(VerifiedVersion{Package: "a", Versions: versions, CheckedWith: with, Checked: checked})
	}
	const day = "2026-11-01"
	checkRefused(t, false, []refusal{
		{"no package", verified(VerifiedVersion{Versions: "^1.0.0", Checked: day}), "package is required"},
		{"a pattern", verified(VerifiedVersion{Package: "a/...", Versions: "^1.0.0", Checked: day}), "not a pattern"},
		{"empty versions", rec("", "", day), "range is empty"},
		{"bad versions", rec("latest", "", day), "not a version"},
		{"no day", rec("^1.0.0", "", ""), "checked is required"},
		{"bad day", rec("^1.0.0", "", "yesterday"), "not a day"},
		{"future", rec("^1.0.0", "", "2999-01-01"), "future"},
		{"with a range", rec("^1.0.0", "^1.0.0", day), "not one version"},
		{"outside", rec(">=1.0.0 <2.0.0", "2.0.0", day), "outside"},
		{"outside caret", rec("^0.2.3", "0.3.0", day), "outside"},
		{"twice", verified(VerifiedVersion{Package: "a", Versions: "^1.0.0", Checked: day}, VerifiedVersion{Package: "a", Versions: "^2.0.0", Checked: day}), "recorded twice"},
	})
	checkAccepted(t, false, map[string]RuleSet{
		"a v version": rec("v2.1.0", "v2.1.0", day),
		"a tilde":     rec("~1.2", "1.2.9", day),
		"a caret":     rec("^0.2.3", "0.2.9", day),
	})
}

func TestDeclarationsRefused(t *testing.T) {
	pack := &Pack{Name: "x", Lang: "go", Dependencies: []string{"example.com/m"}}
	types := func(t ...BodyReplacedType) RuleSet { return RuleSet{BodyReplacedTypes: t} }
	ownType := BodyReplacedType{Type: "example.com/m.T", OwnCode: true, Reason: "r"}
	const userOnly = "own_code is for the rule files of the user only"
	checkRefused(t, false, []refusal{
		{"own_code of a package in a pack", RuleSet{Pack: pack, BodyReplaced: []BodyReplaced{{Package: "example.com/m", OwnCode: true, Reason: "r"}}}, userOnly},
		{"own_code of a type in a pack", RuleSet{Pack: pack, BodyReplacedTypes: []BodyReplacedType{ownType}}, userOnly},
		{"no reason", types(BodyReplacedType{Type: "example.com/m.T"}), "reason is required"},
		{"twice", types(BodyReplacedType{Type: "a-b::T", Reason: "r"}, BodyReplacedType{Type: "a_b::T", Reason: "r"}), "declared twice"},
		{"a pointer", types(BodyReplacedType{Type: "*example.com/m.T", Reason: "r"}), "not the name of a type"},
		{"a package", types(BodyReplacedType{Type: "example.com/m", Reason: "r"}), "not the name of a type"},
		{"type arguments", types(BodyReplacedType{Type: "example.com/m.T[int]", Reason: "r"}), "not the name of a type"},
		{"replaces_bodies in a pack", RuleSet{Pack: pack, ReplacesBodies: true}, "the rule files of the user only"},
		{"flows_unless_body", RuleSet{ReplacesBodies: true, Propagators: []Propagator{{Symbol: "a.F", FlowsUnlessBody: true, Flows: []Flow{{From: "arg0", To: "result"}}}}}, "flows_unless_body"},
	})
	checkRefused(t, true, []refusal{
		{"own_code in the built-in rules", types(ownType), userOnly},
		{"replaces_bodies in the built-in rules", RuleSet{ReplacesBodies: true}, "the rule files of the user only"},
		{"reads_body in the built-in rules", propagators(Propagator{Symbol: "a.F", Pure: true, ReadsBody: true}), "the rule files of the user only"},
	})
	checkAccepted(t, false, map[string]RuleSet{
		"a pack's type": {Pack: pack, BodyReplacedTypes: []BodyReplacedType{{Type: "example.com/m.T", Reason: "r"}}},
	})
}

// The YAML decoder quotes the value that it could not read, and a file of rules can be a link to another file.
func TestRedactValuesHidesWhatTheDecoderQuotes(t *testing.T) {
	var v struct{ A int }
	err := yaml.Unmarshal([]byte("a: root:x:0"), &v)
	if err == nil || !strings.Contains(err.Error(), "root:x") {
		t.Fatalf("the decoder does not quote the value: %v", err)
	}
	if got := RedactValues(err).Error(); strings.Contains(got, "root:x") {
		t.Errorf("the value is still in the message: %s", got)
	}
	if RedactValues(nil) != nil || !strings.Contains(RedactValues(errors.New("plain")).Error(), "plain") {
		t.Error("an error without a value is kept as it is, and no error stays none")
	}
}
