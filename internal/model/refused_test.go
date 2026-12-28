package model

import (
	"errors"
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

func checkAccepted(t *testing.T, builtin bool, sets map[string]RuleSet) {
	t.Helper()
	for name, set := range sets {
		if _, err := Build(set, "x", builtin); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

var userInput = []string{"user_input"}

func sources(s ...Source) RuleSet           { return RuleSet{Sources: s} }
func sinks(s ...Sink) RuleSet               { return RuleSet{Sinks: s} }
func sanitizers(s ...Sanitizer) RuleSet     { return RuleSet{Sanitizers: s} }
func propagators(p ...Propagator) RuleSet   { return RuleSet{Propagators: p} }
func flows(f ...Flow) RuleSet               { return propagators(Propagator{Symbol: "a.F", Flows: f}) }
func calls(c ...CallRow) RuleSet            { return propagators(Propagator{Symbol: "a.F", Calls: c}) }
func runs(r ...RunsRow) RuleSet             { return RuleSet{Runs: r} }
func verified(v ...VerifiedVersion) RuleSet { return RuleSet{VerifiedVersions: v} }

func TestSourcesRefused(t *testing.T) {
	zero, one, two, neg := 0, 1, 2, -1
	field := Source{Kind: KindField, Field: "a.T.f", Labels: userInput}
	ptype := Source{Kind: KindParamType, Type: "a.T", Labels: userInput}
	cb := Source{Kind: KindCallbackParam, Symbol: "a.B", Operand: &zero, Labels: userInput}
	with := func(s Source, change func(*Source)) RuleSet {
		change(&s)
		return sources(s)
	}
	param := Source{Kind: KindParam, Symbol: "a.B", Params: []int{0}, Labels: userInput}
	call := Source{Symbol: "a.B", Labels: userInput}
	checkRefused(t, false, []refusal{
		{"no labels", sources(Source{Symbol: "a.B"}), "labels is required"},
		{"no symbol", sources(Source{Labels: userInput}), "symbol is required"},
		{"unknown kind", sources(Source{Kind: "magic", Labels: userInput}), "unknown kind"},
		{"param negative", with(param, func(s *Source) { s.Params = []int{-1} }), "not a parameter position"},
		{"param with nothing", with(param, func(s *Source) { s.Params = nil }), "params"},
		{"field with symbol", with(field, func(s *Source) { s.Symbol = "a.B" }), "does not use"},
		{"field with params", with(field, func(s *Source) { s.Params = []int{0} }), "does not use"},
		{"field with out", with(field, func(s *Source) { s.Out = []int{0} }), "does not use"},
		{"field implementations", with(field, func(s *Source) { s.Match = MatchImplementations }), "implementations"},
		{"param_type with symbol", with(ptype, func(s *Source) { s.Symbol = "a.B" }), "does not use"},
		{"param_type implementations", with(ptype, func(s *Source) { s.Match = MatchImplementations }), "implementations"},
		{"call_result with params", with(call, func(s *Source) { s.Params = []int{0} }), "does not use"},
		{"callback_param no operand", with(cb, func(s *Source) { s.Operand = nil }), "operand is required"},
		{"callback_param negative operand", with(cb, func(s *Source) { s.Operand = &neg }), "operand is required"},
		{"callback_param negative from", with(cb, func(s *Source) { s.From = &neg }), "from: -1"},
		{"callback_param to before from", with(cb, func(s *Source) { s.From, s.To = &two, &one }), "to: 1"},
		{"callback_param no symbol", with(cb, func(s *Source) { s.Symbol = "" }), "symbol is required"},
		{"callback_param with params", with(cb, func(s *Source) { s.Params = []int{0} }), "does not use"},
		{"callback_param implementations", with(cb, func(s *Source) { s.Match = MatchImplementations }), "does not use match"},
		{"operand on param", with(param, func(s *Source) { s.Operand = &zero }), "does not use"},
		{"from on call_result", with(call, func(s *Source) { s.From = &one }), "does not use"},
		{"siblings on call_result", with(call, func(s *Source) { s.Siblings = true }), "does not use"},
		{"siblings on field", with(field, func(s *Source) { s.Siblings = true }), "does not use"},
		{"siblings on param", with(param, func(s *Source) { s.Siblings = true }), "does not use"},
		{"siblings on callback_param", with(cb, func(s *Source) { s.Siblings = true }), "does not use"},
		{"siblings_func without siblings", with(ptype, func(s *Source) { s.SiblingsFunc = NewSymbolPattern("*#h") }), "siblings_func"},
		{"label with &", with(call, func(s *Source) { s.Labels = []string{"a&b"} }), "has `&`"},
	})
	checkAccepted(t, false, map[string]RuleSet{"field": sources(field), "param_type": sources(ptype), "callback_param": sources(cb), "param": sources(param), "call_result": sources(call)})
}

func TestSinksRefused(t *testing.T) {
	zero, neg := 0, -1
	sink := func(change func(*Sink)) RuleSet {
		s := Sink{Symbol: "a.B", Category: "c"}
		change(&s)
		return sinks(s)
	}
	entry := func(c ArgEntryCond) RuleSet { return sink(func(s *Sink) { s.Unless.ArgEntry = &c }) }
	value := func(c ArgValueCond) RuleSet { return sink(func(s *Sink) { s.Unless.ArgValue = &c }) }
	header := func(c HeaderSetCond) RuleSet { return sink(func(s *Sink) { s.Unless.HeaderSet = &c }) }
	argType := func(c ArgTypeCond) RuleSet { return sink(func(s *Sink) { s.WhenArgType = &c }) }
	v := []string{"v"}
	set := HeaderSetCond{Recv: true, Via: "(p.W).Header", Set: "(p.H).Set", Key: "content-type", Values: []string{"text/plain"}}
	header2 := func(change func(*HeaderSetCond)) RuleSet {
		c := set
		change(&c)
		return header(c)
	}
	part := func(p SinkPart) RuleSet { return sink(func(s *Sink) { s.Parts = []SinkPart{p} }) }
	field := func(change func(*Sink)) RuleSet {
		return sink(func(s *Sink) { s.Field = "X"; change(s) })
	}
	checkRefused(t, false, []refusal{
		{"no symbol", sinks(Sink{Category: "c"}), "symbol is required"},
		{"space around the symbol", sinks(Sink{Symbol: " a.B"}), "space around"},
		{"negative arg", sink(func(s *Sink) { s.Args = []int{-1, 7} }), "not an argument position"},
		{"unknown match", sink(func(s *Sink) { s.Match = "fuzzy" }), "unknown match"},
		{"when_arg_type no types", argType(ArgTypeCond{}), "needs types"},
		{"when_arg_type negative", argType(ArgTypeCond{Arg: -1, Types: v}), "not an argument position"},
		{"when_arg_type recv and arg", argType(ArgTypeCond{Of: CondRecv, Arg: 1, Types: v}), "is not read"},
		{"entry: no argument", entry(ArgEntryCond{Key: "k", Values: v}), "by arg"},
		{"entry: both", entry(ArgEntryCond{Arg: &zero, Named: "h", Key: "k", Values: v}), "by arg"},
		{"entry: no key", entry(ArgEntryCond{Named: "h", Values: v}), "needs key"},
		{"entry: no values", entry(ArgEntryCond{Named: "h", Key: "k"}), "needs values"},
		{"entry: bare star", entry(ArgEntryCond{Named: "h", Key: "k", Values: []string{"*"}}), "matches nothing"},
		{"entry: upper media type", entry(ArgEntryCond{Named: "h", Key: "k", MediaType: true, Values: []string{"Text/Plain"}}), "lower case"},
		{"value: no values", value(ArgValueCond{Arg: 1}), "needs values"},
		{"value: bad arg", value(ArgValueCond{Arg: -1, Values: v}), "not an argument position"},
		{"value: star", value(ArgValueCond{Arg: 1, Values: []string{"*"}}), "matches nothing"},
		{"set: no object", header2(func(c *HeaderSetCond) { c.Recv = false }), "recv: true or by arg"},
		{"set: both objects", header2(func(c *HeaderSetCond) { c.Arg = &zero }), "recv: true or by arg"},
		{"set: no via", header2(func(c *HeaderSetCond) { c.Via = "" }), "needs via"},
		{"set: no values", header2(func(c *HeaderSetCond) { c.Values = nil }), "needs values"},
		{"set: upper media type", header2(func(c *HeaderSetCond) { c.MediaType, c.Values = true, []string{"Text/Plain"} }), "lower case"},
		{"empty named", sink(func(s *Sink) { s.Named = []string{""} }), "name is empty"},
		{"named with a dot", sink(func(s *Sink) { s.Named = []string{"x.y"} }), "not the name of a parameter"},
		{"field without a position", field(func(*Sink) {}), "one position"},
		{"field with two positions", field(func(s *Sink) { s.Args = []int{0, 1} }), "one position"},
		{"field with two names", field(func(s *Sink) { s.Named = []string{"x", "y"} }), "one position"},
		{"field with arg and name", field(func(s *Sink) { s.Args, s.Named = []int{0}, []string{"x"} }), "one position"},
		{"field and parts", field(func(s *Sink) { s.Args, s.Parts = []int{0}, []SinkPart{{Arg: &zero, Field: "Y"}} }), "cannot come with parts"},
		{"field with varargs", field(func(s *Sink) { s.Args, s.Varargs = []int{0}, VarargSet{All: true} }), "not with varargs"},
		{"part without a position", part(SinkPart{Field: "X"}), "is required"},
		{"part arg and recv", part(SinkPart{Arg: &zero, Recv: true, Field: "X"}), "one or the other"},
		{"part arg and named", part(SinkPart{Arg: &zero, Named: "x", Field: "X"}), "one or the other"},
		{"part recv and named", part(SinkPart{Recv: true, Named: "x", Field: "X"}), "one or the other"},
		{"part negative arg", part(SinkPart{Arg: &neg, Field: "X"}), "not an argument position"},
		{"part without a field", part(SinkPart{Arg: &zero}), "field is required"},
		{"part named without a field", part(SinkPart{Named: "x"}), "field is required"},
		{"part with a bad name", part(SinkPart{Named: "1x", Field: "X"}), "not the name of a parameter"},
		{"part with an empty name", part(SinkPart{Arg: &zero, Field: "A..B"}), "not a path of field names"},
		{"part with a pointer step", part(SinkPart{Arg: &zero, Field: "A.*.B"}), "not a path of field names"},
	})
	checkAccepted(t, false, map[string]RuleSet{
		"set by receiver": header(set),
		"set by arg":      header2(func(c *HeaderSetCond) { c.Recv, c.Arg = false, &zero }),
		"entry":           entry(ArgEntryCond{Named: "h", Key: "k", Values: v}),
		"value":           value(ArgValueCond{Arg: 1, MediaType: true, Values: []string{"text/plain", "*+json"}}),
	})
}

func TestSanitizersAndFactsRefused(t *testing.T) {
	san := func(change func(*Sanitizer)) RuleSet {
		s := Sanitizer{Symbol: "a.B", Drops: []string{"x"}}
		change(&s)
		return sanitizers(s)
	}
	marks := func(change func(*Sanitizer)) RuleSet {
		return san(func(s *Sanitizer) {
			s.Adds, s.Neutralises = []string{"a"}, &[]string{"xss"}
			change(s)
		})
	}
	checkRefused(t, false, []refusal{
		{"no drops", sanitizers(Sanitizer{Symbol: "a.B"}), "drops is required"},
		{"expansion without permission", san(func(s *Sanitizer) { s.Symbol, s.Match = "(a.I).M", MatchImplementations }), "allow_sanitizer_expansion"},
		{"neutralises without adds", marks(func(s *Sanitizer) { s.Adds = nil }), "needs adds"},
		{"neutralises with drop *", marks(func(s *Sanitizer) { s.Drops = []string{"*"} }), `drops: ["*"]`},
		{"neutralises with an empty category", marks(func(s *Sanitizer) { s.Neutralises = &[]string{""} }), "empty category"},
		{"adds with &", san(func(s *Sanitizer) { s.Adds = []string{"a&b"} }), "has `&`"},
		{"drops with &", san(func(s *Sanitizer) { s.Drops = []string{"a&b"} }), "has `&`"},
		{"global without symbol", RuleSet{Globals: []GlobalRule{{Holds: HoldsNothing}}}, "symbol is required"},
		{"global without holds", RuleSet{Globals: []GlobalRule{{Symbol: "os.Stderr"}}}, "holds is"},
		{"global with a bad holds", RuleSet{Globals: []GlobalRule{{Symbol: "os.Stderr", Holds: "metadata"}}}, "holds is"},
		{"global with a space", RuleSet{Globals: []GlobalRule{{Symbol: " a.B ", Holds: HoldsNothing}}}, "space around"},
		{"global with /v*x", RuleSet{Globals: []GlobalRule{{Symbol: "x.org/m/v*x/p.V", Holds: HoldsNothing}}}, "whole path element"},
		{"config read with a space", RuleSet{ConfigReads: []ConfigRead{{Symbol: " os.Getenv"}}}, "space around"},
		{"config read with /v* twice", RuleSet{ConfigReads: []ConfigRead{{Symbol: "x.org/m/v*/p/v*.F"}}}, "more than once"},
		{"unknown origin", RuleSet{ConfigReads: []ConfigRead{{Symbol: "os.Getenv", Provenance: Provenance{Origin: "oracle"}}}}, "unknown origin"},
		{"origin llm", sinks(Sink{Symbol: "a.S", Provenance: Provenance{Origin: "llm"}}), "unknown origin"},
		{"origin generated", sinks(Sink{Symbol: "a.S", Provenance: Provenance{Origin: "generated"}}), "unknown origin"},
		{"unknown role", RuleSet{Roles: []RoleRow{{Symbol: "a#B.c", Role: "x"}}}, "want controller_new"},
		{"new without sync_arg", RuleSet{Roles: []RoleRow{{Symbol: "a#B.c", Role: RoleControllerNew}}}, "needs sync_arg"},
		{"add with sync_arg", RuleSet{Roles: []RoleRow{{Symbol: "a#B.c", Role: RoleControllerAdd, SyncArg: "s"}}}, "takes no sync_arg"},
		{"role without symbol", RuleSet{Roles: []RoleRow{{Role: RoleControllerAdd}}}, "symbol is required"},
	})
	checkAccepted(t, false, map[string]RuleSet{
		"an empty list of categories": marks(func(s *Sanitizer) { s.Neutralises = &[]string{} }),
		"plain labels":                san(func(s *Sanitizer) { s.Drops, s.Adds = []string{"a"}, []string{"c"} }),
		"a right /v*":                 {ConfigReads: []ConfigRead{{Symbol: "x.org/m/v*/p.F"}}},
	})
}

func TestMajorWildcardRefused(t *testing.T) {
	const impl = "x.org/m/v*/pkg.I"
	m := "(" + impl + ").M"
	checkRefused(t, false, []refusal{
		{"sink", sinks(Sink{Symbol: m, Match: MatchImplementations}), "implementations"},
		{"sanitizer", sanitizers(Sanitizer{Symbol: m, Match: MatchImplementations, Drops: []string{"l"}, AllowSanitizerExpansion: true}), "implementations"},
		{"propagator", propagators(Propagator{Symbol: m, Match: MatchImplementations, Pure: true}), "implementations"},
		{"source", sources(Source{Symbol: m, Match: MatchImplementations, Labels: userInput}), "implementations"},
		{"sink twice", sinks(Sink{Symbol: "x.org/m/v*/pkg/v*.F"}), "more than once"},
		{"sink partial", sinks(Sink{Symbol: "x.org/v*x/pkg.F"}), "whole path element"},
		{"source field", sources(Source{Kind: KindField, Field: "x.org/v*x/pkg.T.B", Labels: userInput}), "whole path element"},
		{"verified", verified(VerifiedVersion{Package: "x.org/m/v*/pkg/v*", Versions: ">=1.0.0", Checked: "2026-11-23"}), "more than once"},
	})
	checkAccepted(t, false, map[string]RuleSet{
		"one major":   sinks(Sink{Symbol: "(x.org/m/v2/pkg.I).M", Match: MatchImplementations}),
		"exact":       sinks(Sink{Symbol: m, Match: MatchExact}),
		"no wildcard": sinks(Sink{Symbol: "(x.org/m/pkg.I).M", Match: MatchImplementations}),
	})
}

func TestFlowsRefused(t *testing.T) {
	f := func(from, to string, change func(*Flow)) RuleSet {
		fl := Flow{From: from, To: to}
		if change != nil {
			change(&fl)
		}
		return flows(fl)
	}
	keep := func(f *Flow) { f.KeepShape = true }
	alias := func(f *Flow) { f.Alias = true }
	same := func(f *Flow) { f.SameShape = true }
	bare := func(change func(*Flow)) func(*Flow) {
		return func(f *Flow) { f.Bare = true; change(f) }
	}
	through := func(f *Flow) { f.KeepShape, f.ThroughPointer = true, true }
	errs := func(how string) func(*Flow) { return func(f *Flow) { f.ErrorOperands = how } }
	const oneResult, plainArgs = "through_pointer goes with one result", "error_operands goes with a plain flow from args"
	checkRefused(t, false, []refusal{
		{"no flow", propagators(Propagator{Symbol: "a.B"}), "flows is required"},
		{"pure with flows", propagators(Propagator{Symbol: "a.B", Pure: true, Flows: []Flow{{From: "arg0", To: "result"}}}), "contradict"},
		{"bad selector", f("nope", "result", nil), "from"},
		{"varargs with a leading zero", f("vararg01", "result", nil), "from"},
		{"negative vararg", f("vararg-1", "result", nil), "from"},
		{"varargs cell", f("varargs[]", "result", nil), "from"},
		{"varargs part", f("arg0", "varargs.value", nil), "to"},
		{"varargs alias", f("varargs", "result", alias), "plain flow"},
		{"varargs keep_shape", f("varargs", "result", keep), "plain flow"},
		{"varargs same_shape", f("arg0", "varargs", same), "plain flow"},
		{"bare keep_shape", f("arg0", "result", bare(keep)), "bare"},
		{"bare alias", f("arg0", "result", bare(alias)), "bare"},
		{"bare same_shape", f("arg0", "result", bare(same)), "bare"},
		{"bare from a part", f("recv.value", "result", bare(func(*Flow) {})), "bare"},
		{"part keep_shape", f("arg0", "result.value", keep), "named part"},
		{"part alias", f("recv.value", "result", alias), "named part"},
		{"part same_shape", f("arg0.value", "result", same), "named part"},
		{"field of the result, alias", f("arg0", "result.0", alias), "not a field of it"},
		{"field of the result, keep_shape", f("arg0", "result.0", keep), "not a field of it"},
		{"named field of the result, alias", f("arg0", "result.URL", alias), "not a field of it"},
		{"field of an argument, channel", f("arg0", "arg1.URL", func(f *Flow) { f.Channel = true }), "not a field of it"},
		{"field of an argument, same_shape", f("arg0", "arg1.URL", same), "same_shape"},
		{"through_pointer without keep_shape", f("arg0", "result", func(f *Flow) { f.ThroughPointer = true }), "through_pointer"},
		{"through_pointer to an argument", f("arg0", "arg1", through), oneResult},
		{"through_pointer to the receiver", f("arg0", "recv", through), oneResult},
		{"through_pointer to all results", f("arg0", "results", through), oneResult},
		{"error_operands value", f("args", "result", errs("text")), `error_operands is "bare" or "parts", not "text"`},
		{"error_operands from an argument", f("arg0", "result", errs("bare")), plainArgs},
		{"error_operands from the receiver", f("recv", "result", errs("bare")), plainArgs},
		{"error_operands parts without a part", f("args", "result", errs("parts")), "goes with a named part"},
		{"keep_shape to a cell", f("arg0", "arg1[]", keep), "keep_shape goes with the whole destination"},
		{"alias to a cell of the result", f("arg0", "result[]", alias), "alias goes with to: result"},
		{"alias from a cell", f("recv[k]", "result", alias), "alias"},
		{"one shared field", propagators(Propagator{Symbol: "f", Flows: []Flow{{From: "args", To: "result"}}, SharedFields: []int{0}}), "shared_fields"},
		{"repeated shared field", propagators(Propagator{Symbol: "f", Flows: []Flow{{From: "args", To: "result"}}, SharedFields: []int{0, 0}}), "shared_fields"},
		{"negative shared field", propagators(Propagator{Symbol: "f", Flows: []Flow{{From: "args", To: "result"}}, SharedFields: []int{0, -1}}), "shared_fields"},
	})
	checkAccepted(t, false, map[string]RuleSet{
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
	body := func(change func(*Propagator)) RuleSet {
		p := Propagator{Symbol: "a.B", Flows: []Flow{{From: "recv", To: "result"}}, FlowsUnlessBody: true}
		change(&p)
		return propagators(p)
	}
	on := func(c CallRow) RuleSet {
		c.On = "arg0"
		return calls(c)
	}
	checkRefused(t, false, []refusal{
		{"no fn", calls(CallRow{With: WithList{"recv"}}), "fn"},
		{"fn is a result", calls(CallRow{Fn: "result0"}), "is not a position"},
		{"fn is all args", calls(CallRow{Fn: "args"}), "is not a position"},
		{"fn is a cell", calls(CallRow{Fn: "arg0[]"}), "is not a position"},
		{"bad with", calls(CallRow{Fn: "arg0", With: WithList{"nope"}}), "is not a position"},
		{"with is a result", calls(CallRow{Fn: "arg0", With: WithList{"result0"}}), "is not a position"},
		{"with none", calls(CallRow{Fn: "arg0", With: WithList{"none"}}), "to pass nothing write {param: N, from: none}"},
		{"bad ret", calls(CallRow{Fn: "arg0", With: WithList{"recv"}, Ret: "nope"}), "ret"},
		{"ret none", calls(CallRow{Fn: "arg0", With: WithList{"recv"}, Ret: "none"}), "leave ret out when the result is dropped"},
		{"throw none", calls(CallRow{Fn: "arg0", With: WithList{"recv"}, Throw: "none"}), "leave throw out"},
		{"bad throw", calls(CallRow{Fn: "arg0", With: WithList{"recv"}, Throw: "nope"}), "throw"},
		{"ret result[]", calls(CallRow{Fn: "arg0", With: WithList{"recv"}, Ret: "result[]"}), "is not a position"},
		{"ret cell of a result", calls(CallRow{Fn: "arg0", With: WithList{"recv"}, Ret: "result0[]"}), "is not a position"},
		{"ret cell of args", calls(CallRow{Fn: "arg0", With: WithList{"recv"}, Ret: "args[]"}), "ret"},
		{"ret cell, bad index", calls(CallRow{Fn: "arg0", With: WithList{"recv"}, Ret: "arg01[]"}), "ret"},
		{"ret without with", calls(CallRow{Fn: "arg0", Ret: "result0"}), "ret"},
		{"bad mode", calls(CallRow{Fn: "arg0", Mode: "later"}), "want call, go or defer"},
		{"negative writes", calls(CallRow{Fn: "arg0", Writes: map[int]string{-1: "recv"}}), "not a parameter position"},
		{"negative params", calls(CallRow{Fn: "arg0", Params: &neg, With: WithList{"recv"}}), "params"},
		{"checked_by value", calls(CallRow{Fn: "arg0", CheckedBy: "harness"}), "checked_by"},
		{"checked_by on one row only", calls(CallRow{Fn: "arg0", CheckedBy: CallsCheckedByCell}, CallRow{Fn: "arg1"}), "checked_by"},
		{"pure with flows and calls", propagators(Propagator{Symbol: "a.B", Pure: true, Flows: []Flow{{From: "recv", To: "result"}}, Calls: []CallRow{{Fn: "arg0"}}}), "contradict"},
		{"fn and method", calls(CallRow{Fn: "arg0", Method: "write"}), "method"},
		{"method is not a name", calls(CallRow{Method: "a b"}), "not a method name"},
		{"method with ret", calls(CallRow{Method: "write", With: WithList{"arg1"}, Ret: "result0"}), "method"},
		{"on without method", calls(CallRow{On: "arg0", Fn: "arg1"}), "written with method"},
		{"on with a major wildcard", propagators(Propagator{Symbol: "a.com/x/v*.B", Calls: []CallRow{{On: "arg0", Method: "m"}}}), "does not take /v*"},
		{"on is a result", calls(CallRow{On: "result0", Method: "m"}), "is not a position"},
		{"on is all args", calls(CallRow{On: "args", Method: "m"}), "is not a position"},
		{"on with ret", on(CallRow{Method: "m", Ret: "result0"}), "ret"},
		{"on with mode", on(CallRow{Method: "m", Mode: "go"}), "mode"},
		{"Self without on", calls(CallRow{Method: "visit" + SelfPlaceholder}), "is for a row with on"},
		{"suffix without Self", on(CallRow{Method: "visit", SelfStripSuffix: "Impl"}), "self_strip_suffix"},
		{"another placeholder", on(CallRow{Method: "visit{Name}"}), "not a method name"},
		{"flows_unless_body with numeric_flows", body(func(p *Propagator) { p.NumericFlows = []Flow{{From: "arg0", To: "result"}} }), "bodies.read_anyway"},
		{"flows_unless_body with calls", body(func(p *Propagator) { p.Calls = []CallRow{{Fn: "arg0"}} }), "bodies.read_anyway"},
		{"flows_unless_body with pure", body(func(p *Propagator) { p.Pure, p.Flows = true, nil }), "bodies.read_anyway"},
		{"flows_unless_body with reorders", body(func(p *Propagator) { p.Reorders = true }), "bodies.read_anyway"},
		{"flows_unless_body with boundary", body(func(p *Propagator) { p.Boundary = "stored_data" }), "bodies.read_anyway"},
	})
	accepted := map[string]RuleSet{
		"ret with flows": propagators(Propagator{Symbol: "a.B", Flows: []Flow{{From: "recv", To: "result0"}}, Calls: []CallRow{{Fn: "arg0", Ret: "result0"}}}),
	}
	for _, ret := range []string{"recv[]", "recv[k]", "arg2[]", "arg1[k]"} {
		accepted["ret "+ret] = calls(CallRow{Fn: "arg0", With: WithList{"recv"}, Ret: ret})
	}
	checkAccepted(t, false, accepted)

	cell := CallRow{Fn: "arg0", CheckedBy: CallsCheckedByCell}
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
	row := func(r RunsRow) RuleSet { return runs(r) }
	x := []string{"x"}
	checkRefused(t, false, []refusal{
		{"unknown kind", row(RunsRow{Symbol: "a#B.c", Runs: "arg0"}), "want receiver"},
		{"unknown kind with trait", row(RunsRow{Symbol: "a::f", Runs: "bogus", Trait: "T", Method: "m"}), "want receiver"},
		{"no symbol", row(RunsRow{Runs: RunsReceiver}), "symbol is required"},
		{"space", row(RunsRow{Symbol: " a#B.c", Runs: RunsReceiver}), "space around"},
		{"type_impl without trait", row(RunsRow{Symbol: "a::f", Runs: RunsTypeImpl, Method: "m"}), "needs trait and method"},
		{"type_impl with methods", row(RunsRow{Symbol: "a::f", Runs: RunsTypeImpl, Trait: "T", Method: "m", Methods: x}), "takes no methods"},
		{"held_closures without methods", row(RunsRow{Symbol: "a::T", Runs: RunsHeldClosures}), "needs methods"},
		{"held_closures with trait", row(RunsRow{Symbol: "a::T", Runs: RunsHeldClosures, Methods: x, Trait: "T"}), "takes no trait or method"},
		{"given_closures with at", row(RunsRow{Symbol: "a::T", Runs: RunsGivenClosures, Methods: x, At: "arg0"}), "takes no at or format"},
		{"receiver with method", row(RunsRow{Symbol: "a#B.c", Runs: RunsReceiver, Method: "m"}), "takes no trait or method"},
		{"operands without at", row(RunsRow{Symbol: "a.B", Runs: RunsOperands}), "want argN"},
		{"at is not an argument", row(RunsRow{Symbol: "a.B", Runs: RunsOperands, At: "recv"}), "want argN"},
		{"format is not an argument", row(RunsRow{Symbol: "a.B", Runs: RunsOperands, At: "arg0", Format: "x"}), "want argN"},
		{"operands with methods", row(RunsRow{Symbol: "a.B", Runs: RunsOperands, At: "arg0", Methods: x}), "takes no methods"},
		{"chain without methods", row(RunsRow{Symbol: "a.B", Runs: RunsChain, At: "arg0"}), "needs methods"},
		{"methods with format", row(RunsRow{Symbol: "a.B", Runs: RunsMethods, At: "arg0", Format: "arg1", Methods: x}), "takes no format"},
		{"receiver with at", row(RunsRow{Symbol: "a.B", Runs: RunsReceiver, At: "arg0"}), "takes no at"},
	})
	checkAccepted(t, true, map[string]RuleSet{
		"go": runs(RunsRow{Symbol: "fmt.Printf", Runs: RunsOperands, At: "arg1", Format: "arg0"}, RunsRow{Symbol: "errors.Is", Runs: RunsChain, At: "arg0", Methods: x}, RunsRow{Symbol: "sort.Sort", Runs: RunsMethods, At: "arg0", Methods: x}),
		"rust": runs(
			RunsRow{Symbol: "std::mem::drop", Runs: RunsTypeImpl, Trait: "std::ops::Drop", Method: "drop"},
			RunsRow{Symbol: "std::ops::FromResidual", Runs: RunsConvertsError, Methods: x, Trait: "std::convert::From", Method: "from"},
			RunsRow{Symbol: "std::iter::Iterator", Runs: RunsHeldClosures, Methods: x},
			RunsRow{Symbol: "std::iter::Iterator", Runs: RunsGivenClosures, Methods: x}),
	})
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
