package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sites"
)

// One entry for two ways never says more of a place than the two entries would: after any steps before and after, the
// entry has markMade only where both ways have it. The other marks do not change what it says.
func TestMadeMarkMeetNeverClaimsMore(t *testing.T) {
	var all []flowMark
	for _, m := range allMarks {
		for _, p := range []flowMark{0, markMade, markCut, markMade | markCut} {
			all = append(all, m|p)
		}
	}
	made := func(m flowMark) bool { return m&markMade != 0 }
	for _, a := range all {
		for _, b := range all {
			for _, x := range all {
				for _, y := range all {
					if made(x.then(a.meet(b)).then(y)) && !(made(x.then(a).then(y)) && made(x.then(b).then(y))) {
						t.Fatalf("%q, the ways %q and %q, then %q: made by one entry, not by both ways", x, a, b, y)
					}
				}
			}
		}
	}
}

func TestMadeMarkThen(t *testing.T) {
	const m, c = markMade, markCut
	for _, x := range []struct{ first, later, want flowMark }{
		{0, m, m},         // made
		{m, 0, m},         // and passed on
		{m, c, c},         // and read out or written elsewhere
		{c, m, c | m},     // read out before it was made: made all the same
		{m | c, 0, m | c}, // a callee that made it of what it read out, then a step that leaves it
		{m, markWidened, m | markWidened},
	} {
		if got := x.first.then(x.later); got != x.want {
			t.Errorf("%q then %q = %q, want %q", x.first, x.later, got, x.want)
		}
	}
}

// The finding of a sink that reads a field is left out for the reported finding of a call that makes the object, of the
// same source and label: not for another sink that reads the value whole, and not for a label that call has no finding of.
func TestLeaveOutMadeNeedsTheMakersFinding(t *testing.T) {
	sink := func(symbol, field string, args ...int) *sites.Site {
		return &sites.Site{ID: symbol, Symbol: symbol, Category: "ssrf", Sink: []model.Sink{{Category: "ssrf", Field: field, Args: args}}}
	}
	rules := &model.Rules{
		Sinks:       map[string][]model.Sink{"mk": {{Category: "ssrf", Args: []int{0}}}, "send": {{Category: "ssrf", Field: "URL"}}},
		Propagators: map[string][]model.Propagator{"mk": {{Flows: []model.Flow{{From: "arg0", To: "result.URL"}}}}},
	}
	e := &Engine{made: newMadePairs(rules)}
	if e.made == nil {
		t.Fatal("no pair")
	}
	for _, c := range []struct {
		name, other, label string
		left               bool
	}{
		{"the maker", "mk", "a", false},
		{"another sink", "get", "a", true},
		{"another label of the maker", "mk", "b", true},
	} {
		send := findingKey{"src", "send"}
		merged := map[findingKey]*rawFinding{
			send:             {origin: "src", site: sink("send", "URL"), labels: map[string]bool{"a": true}, mark: markMade},
			{"src", c.other}: {origin: "src", site: sink(c.other, "", 0), labels: map[string]bool{c.label: true}},
		}
		e.leaveOutMade(merged)
		if _, left := merged[send]; left != c.left {
			t.Errorf("%s: the send finding is left %t, want %t", c.name, left, c.left)
		}
	}
}

// The cell's mark is kept on a way that a hop marks as widened and then guessed: the value may have left its field
// before that hop.
func TestMarkOfKeepsTheCellsCut(t *testing.T) {
	var s state
	s.marks.set(ref{}, markCut)
	if m := s.markOf(found{then: markWidenedThenGuessed}); m != markWidenedThenGuessed|markCut {
		t.Errorf("the mark is %s", m)
	}
}
