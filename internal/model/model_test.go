package model

import (
	"testing"
)

func TestParseSelector(t *testing.T) {
	good := map[string]Selector{
		"recv":    {Kind: SelRecv},
		"arg0":    {Kind: SelArg},
		"arg12":   {Kind: SelArg, Index: 12},
		"args":    {Kind: SelArg, All: true},
		"result":  {Kind: SelResult},
		"result1": {Kind: SelResult, Index: 1},
		"results": {Kind: SelResult, All: true},
	}
	for in, want := range good {
		got, err := ParseSelector(in)
		if err != nil || got != want {
			t.Errorf("ParseSelector(%q) = %+v, %v; want %+v", in, got, err, want)
		}
	}
	// strconv.Atoi took a sign and leading zeros: arg+1 and arg01 were read as arg1, result+0 as result0 (a misspelling that went through)
	for _, in := range []string{"", "arg", "arg-1", "argx", "res", "receiver", "arg+1", "arg01", "arg00", "result+0", "result01", "arg 1", "arg1 ", "arg１", "recv[]", "arg0[k]"} {
		if _, err := ParseSelector(in); err == nil {
			t.Errorf("ParseSelector(%q) succeeded", in)
		}
	}
}

func TestMerge(t *testing.T) {
	a := built(t, "a", RuleSet{
		Sources: []Source{{Symbol: "a.Src", Labels: []string{"user_input"}}},
		Sinks:   []Sink{{Symbol: "a.Sink", Args: []int{0}}},
	})
	b := built(t, "b", RuleSet{
		Sinks:      []Sink{{Symbol: "a.Sink", Accepts: []string{"user_input"}}},
		Sanitizers: []Sanitizer{{Symbol: "a.San", Drops: []string{"*"}}},
	})
	r := Merge(a, b)
	if len(r.CallSources["a.Src"]) != 1 || r.CallSources["a.Src"][0].Kind != KindCallResult {
		t.Errorf("call source not indexed: %+v", r.CallSources)
	}
	if len(r.Sinks["a.Sink"]) != 2 {
		t.Errorf("sink entries should accumulate: %+v", r.Sinks)
	}
	if !r.HasModel("a.San") || r.HasModel("a.Sink") {
		t.Errorf("HasModel is wrong")
	}
}

func TestPureModel(t *testing.T) {
	r := Merge(built(t, "t", RuleSet{Propagators: []Propagator{{Symbol: "a.Lock", Pure: true}}}))
	if !r.HasModel("a.Lock") {
		t.Error("a pure function is modelled")
	}
}

func TestOrigins(t *testing.T) {
	plain := RuleSet{Sinks: []Sink{{Symbol: "a.S"}}}
	rs := built(t, "rules.yaml", plain)
	if rs.Sinks[0].Origin != OriginHuman {
		t.Errorf("a user rule defaults to human, got %q", rs.Sinks[0].Origin)
	}
	b, err := Build(RuleSet{Sinks: []Sink{{Symbol: "a.S"}}}, "builtin:x.yaml", true)
	if err != nil {
		t.Fatal(err)
	}
	if b.Sinks[0].Origin != OriginBuiltin {
		t.Errorf("a built-in rule defaults to builtin, got %q", b.Sinks[0].Origin)
	}
	d := built(t, "x", RuleSet{DefaultOrigin: OriginLLM, Sinks: []Sink{
		{Symbol: "a.S", Provenance: Provenance{DecidedAt: "2026-11-20", Rationale: "r", ModelVersion: "m"}},
		{Symbol: "a.T", Provenance: Provenance{Origin: OriginHuman}},
	}})
	if d.Sinks[0].Origin != OriginLLM || d.Sinks[1].Origin != OriginHuman {
		t.Errorf("origins = %q, %q", d.Sinks[0].Origin, d.Sinks[1].Origin)
	}
}

func TestWithoutOriginLeavesTheLLMRulesOut(t *testing.T) {
	llm := Provenance{Origin: OriginLLM, DecidedAt: "d", Rationale: "r", ModelVersion: "m"}
	rs := built(t, "x", RuleSet{
		Sanitizers:  []Sanitizer{{Symbol: "a.Human", Drops: []string{"x"}}, {Symbol: "a.Machine", Drops: []string{"x"}, Provenance: llm}},
		Propagators: []Propagator{{Symbol: "a.P", Pure: true, Provenance: llm}},
	})
	r := WithoutOrigin(OriginLLM, rs)
	if !r.DeterministicOnly || r.IgnoredModels != 2 {
		t.Errorf("deterministic = %v, ignored = %d", r.DeterministicOnly, r.IgnoredModels)
	}
	if !r.HasModel("a.Human") || r.HasModel("a.Machine") || r.HasModel("a.P") {
		t.Error("only the rules decided by an LLM must be gone")
	}
}

// A global that an LLM decided holds nothing is left out too: with it, the run is not the deterministic one (a read of the variable
// would give no taint) and the count of the rules left out is short.
func TestWithoutOriginLeavesTheLLMGlobalsOut(t *testing.T) {
	llm := Provenance{Origin: OriginLLM, DecidedAt: "d", Rationale: "r", ModelVersion: "m"}
	rs := built(t, "x", RuleSet{Globals: []GlobalRule{{Symbol: "os.Stdout", Holds: "nothing"}, {Symbol: "os.Stderr", Holds: "nothing", Provenance: llm}}})
	r := WithoutOrigin(OriginLLM, rs)
	if r.IgnoredModels != 1 {
		t.Errorf("ignored = %d, want 1", r.IgnoredModels)
	}
	if !r.GlobalsHoldNothing["os.Stdout"] || r.GlobalsHoldNothing["os.Stderr"] {
		t.Errorf("only the global decided by an LLM must be gone: %v", r.GlobalsHoldNothing)
	}
}

func TestCallbackParamIsIndexedBySymbolWithItsSetsCounting(t *testing.T) {
	one, two := 1, 2
	route := Source{Kind: KindCallbackParam, Symbol: "a.Route", Operand: &one, From: &one, To: &two, Labels: []string{"user_input"}}
	a := built(t, "a", RuleSet{Sources: []Source{route}})
	b := built(t, "b", RuleSet{SelfFirst: true, Sources: []Source{{Kind: KindCallbackParam, Symbol: "a.Rs", Operand: &one, Labels: []string{"user_input"}}}})
	r := Merge(a, b)
	g := r.CallbackParams["a.Route"]
	if len(g) != 1 || *g[0].Operand != 1 || *g[0].From != 1 || *g[0].To != 2 || g[0].SelfFirst {
		t.Errorf("a.Route: %+v", g)
	}
	if g := r.CallbackParams["a.Rs"]; len(g) != 1 || !g[0].SelfFirst || g[0].From != nil {
		t.Errorf("a.Rs: %+v", g)
	}
	if len(r.ParamFuncs)+len(r.ParamTypes)+len(r.CallSources) != 0 {
		t.Errorf("a callback_param is no other kind of source")
	}
}

func TestSymbolPatternMatch(t *testing.T) {
	for _, c := range []struct {
		pattern, sym string
		want         bool
	}{
		{"*/routes/*#onRequest", "package:app/routes/index.dart#onRequest", true},
		{"*/routes/*#onRequest", "package:app/routes/a/%5Bid%5D.dart#onRequest", true},
		{"*/routes/*#onRequest", "package:app/lib/cases.dart#onRequest", false},
		{"*/routes/*#onRequest", "package:app/routes/index.dart#helper", false},
		{"*/routes/*#onRequest", "package:app/routes/index.dart#onRequestX", false},
		{"a.B", "a.B", true},
		{"a.B", "a.BC", false},
		{"*", "anything", true},
	} {
		if got := NewSymbolPattern(c.pattern).Match(c.sym); got != c.want {
			t.Errorf("SymbolPattern(%q).Match(%q) = %v, want %v", c.pattern, c.sym, got, c.want)
		}
	}
}

func TestSinkNamed(t *testing.T) {
	rs := built(t, "ok", RuleSet{Sinks: []Sink{
		{Symbol: "a.B", Named: []string{"kind"}},
		{Symbol: "a.C", Named: []string{"r"}, Field: "url"},
		{Symbol: "a.D", Parts: []SinkPart{{Named: "r", Field: "url"}}},
	}})
	if got := rs.Sinks[0].WholeArgs(3); len(got) != 0 {
		t.Errorf("named and no args is not every argument: %v", got)
	}
	if p := rs.Sinks[1].PartList(); len(p) != 1 || p[0].Named != "r" || p[0].Field != "url" {
		t.Errorf("short form by name: %+v", p)
	}
}

func TestSinkParts(t *testing.T) {
	one := 1
	rs := built(t, "ok", RuleSet{Sinks: []Sink{
		{Symbol: "a.Short", Args: []int{1}, Field: "A.B"},
		{Symbol: "a.Recv", Recv: true, Field: "Path"},
		{Symbol: "a.Parts", Args: []int{0}, Parts: []SinkPart{{Arg: &one, Field: "[].SQL"}, {Recv: true, Field: "X"}}},
		{Symbol: "a.Plain", Args: []int{2}},
	}})
	short, recv, parts, plain := rs.Sinks[0], rs.Sinks[1], rs.Sinks[2], rs.Sinks[3]
	if p := short.PartList(); len(p) != 1 || p[0].Arg == nil || *p[0].Arg != 1 || p[0].Field != "A.B" {
		t.Errorf("short form: %+v", p)
	}
	if got := short.WholeArgs(3); len(got) != 0 || short.WholeRecv() {
		t.Errorf("the short form reads its position by the part only: %v %v", got, short.WholeRecv())
	}
	if p := recv.PartList(); len(p) != 1 || !p[0].Recv || p[0].Field != "Path" || recv.WholeRecv() {
		t.Errorf("recv short form: %+v", p)
	}
	if got := parts.WholeArgs(3); len(got) != 1 || got[0] != 0 {
		t.Errorf("args beside parts are whole, and no other argument is: %v", got)
	}
	if got := plain.WholeArgs(3); len(got) != 1 || got[0] != 2 {
		t.Errorf("a sink without parts is as it was: %v", got)
	}
	if (&Sink{}).HasParts() {
		t.Error("no parts")
	}
	if got := (&Sink{}).WholeArgs(2); len(got) != 2 {
		t.Errorf("no args and no parts is every argument: %v", got)
	}
	if got := (&Sink{Parts: []SinkPart{{Recv: true, Field: "X"}}}).WholeArgs(2); len(got) != 0 {
		t.Errorf("parts and no args is not every argument: %v", got)
	}
}
