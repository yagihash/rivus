package model

import "testing"

type oneImpl struct{}

func (oneImpl) Implementations(string) ([]string, error) { return []string{"a.S.m"}, nil }

// The rows of a set with self_first say so where they are indexed, also the rows that Expand makes for implementations.
func TestRowsKeepSelfFirstOfTheirSet(t *testing.T) {
	for _, self := range []bool{true, false} {
		rs := built(t, "b", RuleSet{Name: "a/b", SelfFirst: self,
			Sources:    []Source{{Symbol: "a.T.m", Out: []int{0}, Labels: []string{"user_input"}, Match: MatchImplementations}},
			Sinks:      []Sink{{Symbol: "a.T.m", Category: "c", Match: MatchImplementations}},
			Sanitizers: []Sanitizer{{Symbol: "a.T.m", Drops: []string{"x"}, Match: MatchImplementations, AllowSanitizerExpansion: true}},
		})
		r := Merge(rs)
		r.Expand(oneImpl{}, 0)
		for _, sym := range []string{"a.T.m", "a.S.m"} {
			if len(r.CallSources[sym]) != 1 || len(r.Sinks[sym]) != 1 || len(r.Sanitizers[sym]) != 1 {
				t.Fatalf("%s: rows %d %d %d", sym, len(r.CallSources[sym]), len(r.Sinks[sym]), len(r.Sanitizers[sym]))
			}
			got := []bool{r.CallSources[sym][0].SelfFirst, r.Sinks[sym][0].SelfFirst, r.Sanitizers[sym][0].SelfFirst}
			for i, g := range got {
				if g != self {
					t.Errorf("self_first %v, %s, row %d: SelfFirst %v", self, sym, i, g)
				}
			}
		}
		if rs.Sinks[0].SelfFirst || rs.Sanitizers[0].SelfFirst || rs.Sources[0].SelfFirst {
			t.Error("the rows of the set were changed")
		}
	}
}

// A row on a function of Rust counts the receiver as arg0 in a set that says nothing of it, as the set of a rule file
// does. A row on a function of Go or of Dart does not.
func TestRowsOfARustFunctionCountSelfFirst(t *testing.T) {
	for sym, want := range map[string]bool{
		"krate::f": true, "krate::T::m": true, "<krate::T as krate::Trait>::m": true,
		"example.com/m/p.F": false, "(*example.com/m/p.T).M": false,
		"package:app/a.dart#C.m": false, "file:a.dart#f": false, "dart:core#print": false,
	} {
		r := Merge(built(t, "b", RuleSet{Name: "a/b", Sinks: []Sink{{Symbol: sym, Category: "c"}}}))
		if got := r.Sinks[sym][0].SelfFirst; got != want {
			t.Errorf("%s: SelfFirst %v, want %v", sym, got, want)
		}
	}
}
