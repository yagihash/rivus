package taint

import "testing"

// A pair stays spare only while nothing but spare entries says it, and then at the lowest of their ranks, in whichever order
// they say it.
func TestSpareAliasOrder(t *testing.T) {
	slot, target := Loc{Path: "/a"}, Loc{Path: "/b"}
	spare := func(s *state, r spareRank) { s.addSpareAlias(slot, target, r) }
	for name, tc := range map[string]struct {
		say  func(s *state)
		want spareRank
	}{
		"spare only":      {func(s *state) { spare(s, spareSome); spare(s, spareSome) }, spareSome},
		"spare, then not": {func(s *state) { spare(s, spareSome); s.addAlias(slot, target) }, spareNot},
		"not, then spare": {func(s *state) { s.addAlias(slot, target); spare(s, spareSome) }, spareNot},
		"last":            {func(s *state) { spare(s, spareShared) }, spareShared},
		"last, then some": {func(s *state) { spare(s, spareShared); spare(s, spareSome) }, spareSome},
		"some, then last": {func(s *state) { spare(s, spareSome); spare(s, spareShared) }, spareSome},
	} {
		s := &state{}
		tc.say(s)
		if got := s.spareAlias[[2]Loc{slot, target}]; got != tc.want {
			t.Errorf("%s: rank = %d, want %d", name, got, tc.want)
		}
	}
}
