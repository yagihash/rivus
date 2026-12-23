package taint

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

// A recursion that returns its parameter or a part of it keeps both flows: the element of the whole parameter does not stand
// for that of the part when it keeps the shape (testdata/go/cases/wholepart). With more parts than an output holds, they are
// merged into a whole without a shape, which does stand for them, so the rounds still end (testdata/go/cases/wholepartwide).
// A recursion into three child fields makes parts below parts: those are dropped, so the whole keeps its shape and a field
// that nothing was written to is not reported (testdata/go/cases/wholeparttree).
// Outside a call cycle no part is dropped before the merge (testdata/go/cases/wholepartown).
// A part below a part that the code returns itself stays while the output holds them all (testdata/go/cases/wholepartdeep),
// and goes, however few they are, in a recursion that goes down into its parameter or takes a child of what it gets back
// (testdata/go/cases/wholepartmutual).
func TestAKeptWholeDoesNotAbsorbAPart(t *testing.T) {
	checkCase(t, "wholepart")
	checkCase(t, "wholepartwide")
	checkCase(t, "wholeparttree")
	checkCase(t, "wholepartown")
	checkCase(t, "wholepartdeep")
	checkCase(t, "wholepartmutual")
}

// A join drops a part under the element of the whole parameter only when the whole has no shape, and joining the same
// summaries again changes nothing.
func TestJoinAbsorbsAPartOnlyUnderAFlatWhole(t *testing.T) {
	sum := func(path string, keep bool) *Summary {
		return &Summary{Func: "m.f", Outputs: []Output{{Kind: OutResult, Elems: []OutElem{{E: ParamElem(0, path), KeepShape: keep}}}}}
	}
	for _, c := range []struct {
		keep bool
		want int
	}{{true, 2}, {false, 1}} {
		j := joinSummaries(sum("", c.keep), sum("/L", true))
		if got := len(j.Outputs[0].Elems); got != c.want {
			t.Errorf("whole with KeepShape %v: %d elements, want %d", c.keep, got, c.want)
		}
		if again := joinSummaries(j, sum("/L", true)); again.Sig != j.Sig {
			t.Errorf("whole with KeepShape %v: a second join changes the summary", c.keep)
		}
	}
}

// A join of a kept-shape whole drops a part that goes further down than another part, and no other part, when the output
// has more elements than it holds; from then on it drops them, or the rounds would take turns.
func TestJoinDropsARepeatedPartOfAFullOutput(t *testing.T) {
	sum := func(paths ...string) *Summary {
		o := Output{Kind: OutResult}
		for _, p := range paths {
			o.Elems = append(o.Elems, OutElem{E: ParamElem(0, p), KeepShape: true})
		}
		return &Summary{Func: "m.f", Outputs: []Output{o}}
	}
	paths := func(s *Summary) []string {
		var got []string
		for _, oe := range s.Outputs[0].Elems {
			got = append(got, oe.E.Path())
		}
		return got
	}
	small := joinSummaries(sum("", "/Lo"), sum("/Lo/Eq", "/Eq/Hi"))
	if got, want := paths(small), []string{"", "/Eq/Hi", "/Lo", "/Lo/Eq"}; !slices.Equal(got, want) {
		t.Errorf("paths of a small output %q, want %q", got, want)
	}
	var below []string
	for i := range maxOutElems - 1 {
		below = append(below, "/Lo/F"+strconv.Itoa(i))
	}
	full := joinSummaries(sum("", "/Lo", "/Eq/Hi"), sum(below...))
	if got, want := paths(full), []string{"", "/Eq/Hi", "/Lo"}; !slices.Equal(got, want) {
		t.Errorf("paths of a full output %q, want %q", got, want)
	}
	again := joinSummaries(full, sum("/Lo/Eq"))
	if got, want := paths(again), paths(full); !slices.Equal(got, want) {
		t.Errorf("paths after another join %q, want %q", got, want)
	}
}

// What is left out of the output of a recursion is told (out_trimmed); an output that holds all its parts loses none.
func TestLeftOutPartsAreTold(t *testing.T) {
	for name, want := range map[string]bool{"wholeparttree": true, "wholepartmutual": true, "wholepartdeep": false} {
		res, _ := runCase(t, name)
		got := slices.ContainsFunc(res.Uncertainties, func(u *Uncertainty) bool {
			return u.Kind == KindDepthLimit && strings.HasPrefix(u.Detail, "out_trimmed:")
		})
		if got != want {
			t.Errorf("%s: out_trimmed recorded: %v, want %v", name, got, want)
		}
	}
}
