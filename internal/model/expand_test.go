package model

import (
	"fmt"
	"testing"
)

type fakeResolver map[string][]string

func (f fakeResolver) Implementations(symbol string) ([]string, error) {
	impls, ok := f[symbol]
	if !ok {
		return nil, fmt.Errorf("%s is not an interface method", symbol)
	}
	return impls, nil
}

func rules(t *testing.T, rs RuleSet) *Rules {
	t.Helper()
	return Merge(built(t, "test", rs))
}

// implSink is a sink over the implementations of symbol.
func implSink(symbol string) Sink { return Sink{Symbol: symbol, Match: MatchImplementations} }

// aliasOver is a model over the implementations of symbol whose result is the same storage as from.
func aliasOver(symbol, from string) Propagator {
	return Propagator{Symbol: symbol, Match: MatchImplementations, Flows: []Flow{{From: from, To: "result", Alias: true}}}
}

func TestExpandSinkOverImplementations(t *testing.T) {
	sink := implSink("(p.Writer).Write")
	sink.Category = "out"
	r := rules(t, RuleSet{Sinks: []Sink{sink}})
	got := r.Expand(fakeResolver{"(p.Writer).Write": {"(*p.A).Write", "(p.B).Write"}}, 0)
	if len(got) != 1 || got[0].Count != 2 || got[0].Limited {
		t.Fatalf("expansions = %+v", got)
	}
	for _, sym := range []string{"(*p.A).Write", "(p.B).Write"} {
		sinks := r.Sinks[sym]
		if len(sinks) != 1 || sinks[0].Category != "out" || sinks[0].Match != MatchExact {
			t.Errorf("%s: sinks = %+v", sym, sinks)
		}
	}
	// The rule for the interface method itself stays: it matches the calls
	// made through the interface.
	if len(r.Sinks["(p.Writer).Write"]) != 1 {
		t.Error("the interface method rule must stay")
	}
}

func TestExpandStopsAtTheLimit(t *testing.T) {
	sink := implSink("(p.I).M")
	sink.MaxImplementations = 2
	r := rules(t, RuleSet{Sinks: []Sink{sink}})
	got := r.Expand(fakeResolver{"(p.I).M": {"(p.A).M", "(p.B).M", "(p.C).M"}}, 100)
	if len(got) != 1 || !got[0].Limited || got[0].Count != 3 || got[0].Max != 2 {
		t.Fatalf("expansions = %+v", got)
	}
	// No partial expansion: a half expanded rule would hide which half.
	for _, sym := range []string{"(p.A).M", "(p.B).M", "(p.C).M"} {
		if len(r.Sinks[sym]) != 0 {
			t.Errorf("%s was expanded although the limit was exceeded", sym)
		}
	}
}

func TestExpandUsesTheDefaultLimit(t *testing.T) {
	r := rules(t, RuleSet{Sinks: []Sink{implSink("(p.I).M")}})
	got := r.Expand(fakeResolver{"(p.I).M": {"(p.A).M", "(p.B).M"}}, 1)
	if !got[0].Limited || got[0].Max != 1 {
		t.Fatalf("the default limit was not applied: %+v", got)
	}
}

func TestExpandReportsRulesThatCannotBeExpanded(t *testing.T) {
	r := rules(t, RuleSet{Sinks: []Sink{implSink("p.NotAnInterface")}})
	got := r.Expand(fakeResolver{}, 0)
	if len(got) != 1 || got[0].Note == "" || got[0].Count != 0 {
		t.Fatalf("expansions = %+v", got)
	}
}

func TestSanitizerExpansionNeedsExplicitPermission(t *testing.T) {
	set := func(allow bool) RuleSet {
		return RuleSet{Sanitizers: []Sanitizer{{Symbol: "(p.I).Clean", Drops: []string{"x"}, Match: MatchImplementations, AllowSanitizerExpansion: allow}}}
	}
	if _, err := Build(set(false), "t", false); err == nil {
		t.Fatal("a sanitizer must not be expanded without allow_sanitizer_expansion")
	}
	r := rules(t, set(true))
	r.Expand(fakeResolver{"(p.I).Clean": {"(p.A).Clean"}}, 0)
	if len(r.Sanitizers["(p.A).Clean"]) != 1 {
		t.Error("an allowed sanitizer expansion did not happen")
	}
}

func TestExpandCoversSourcesAndPropagators(t *testing.T) {
	r := rules(t, RuleSet{
		Sources:     []Source{{Symbol: "(p.I).Read", Labels: []string{"user_input"}, Match: MatchImplementations}},
		Propagators: []Propagator{{Symbol: "(p.I).Copy", Flows: []Flow{{From: "arg0", To: "result"}}, Match: MatchImplementations}},
	})
	r.Expand(fakeResolver{"(p.I).Read": {"(p.A).Read"}, "(p.I).Copy": {"(p.A).Copy"}}, 0)
	if len(r.CallSources["(p.A).Read"]) != 1 || len(r.Propagators["(p.A).Copy"]) != 1 {
		t.Errorf("sources/propagators not expanded: %+v %+v", r.CallSources, r.Propagators)
	}
}

// Two interfaces that one type implements both copy their alias model to its method: the same
// argument is not a conflict, and a conflict does not take the alias models of other functions
// with it.
func TestAliasModelsSurviveAnExpansionThatCopiesThemTwice(t *testing.T) {
	r := rules(t, RuleSet{Propagators: []Propagator{
		aliasOver("(m.A).With", "recv"), aliasOver("(m.B).With", "recv"),
		{Symbol: "other.Unrelated", Flows: []Flow{{From: "arg0", To: "result", Alias: true}}},
	}})
	r.Expand(fakeResolver{"(m.A).With": {"(*m.T).With"}, "(m.B).With": {"(*m.T).With"}}, 0)
	if err := r.Validate(); err != nil {
		t.Errorf("the same argument twice is a conflict: %v", err)
	}
	aliases, _ := r.AliasArgs()
	if _, ok := aliases["other.Unrelated"]; !ok || len(aliases) == 0 {
		t.Errorf("aliases = %v", aliases)
	}

	// different arguments are a conflict, and the other symbols keep theirs
	r = rules(t, RuleSet{Propagators: []Propagator{
		aliasOver("(m.A).With", "arg0"), aliasOver("(m.B).With", "arg1"),
		{Symbol: "other.Unrelated", Flows: []Flow{{From: "arg0", To: "result", Alias: true}}},
	}})
	r.Expand(fakeResolver{"(m.A).With": {"(*m.T).With"}, "(m.B).With": {"(*m.T).With"}}, 0)
	if err := r.Validate(); err == nil {
		t.Error("two different arguments for one function pass the validation after the expansion")
	}
	aliases, _ = r.AliasArgs()
	if _, ok := aliases["other.Unrelated"]; !ok {
		t.Errorf("an alias model of another function is lost: %v", aliases)
	}
}
