package taint

import "testing"

// A pair stays Spare only while nothing but Spare entries says it, in whichever order the two say it.
func TestSpareAliasOrder(t *testing.T) {
	slot, target := Loc{Path: "/a"}, Loc{Path: "/b"}
	for name, tc := range map[string]struct {
		say   func(s *state)
		spare bool
	}{
		"spare only":      {func(s *state) { s.addSpareAlias(slot, target); s.addSpareAlias(slot, target) }, true},
		"spare, then not": {func(s *state) { s.addSpareAlias(slot, target); s.addAlias(slot, target) }, false},
		"not, then spare": {func(s *state) { s.addAlias(slot, target); s.addSpareAlias(slot, target) }, false},
	} {
		s := &state{}
		tc.say(s)
		if got := s.spareAlias[[2]Loc{slot, target}]; got != tc.spare {
			t.Errorf("%s: spare = %v, want %v", name, got, tc.spare)
		}
	}
}
