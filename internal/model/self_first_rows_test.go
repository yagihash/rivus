package model

import "testing"

type oneImpl struct{}

func (oneImpl) Implementations(string) ([]string, error) { return []string{"a::S::m"}, nil }

// The rows of a set with self_first say so where they are indexed, also the rows that Expand makes for implementations.
func TestRowsKeepSelfFirstOfTheirSet(t *testing.T) {
	for _, self := range []bool{true, false} {
		rs := built(t, "b", RuleSet{Name: "a/b", SelfFirst: self,
			Sources:    []Source{{Symbol: "a::T::m", Out: []int{0}, Labels: []string{"user_input"}, Match: MatchImplementations}},
			Sinks:      []Sink{{Symbol: "a::T::m", Category: "c", Match: MatchImplementations}},
			Sanitizers: []Sanitizer{{Symbol: "a::T::m", Drops: []string{"x"}, Match: MatchImplementations, AllowSanitizerExpansion: true}},
		})
		r := Merge(rs)
		r.Expand(oneImpl{}, 0)
		for _, sym := range []string{"a::T::m", "a::S::m"} {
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
