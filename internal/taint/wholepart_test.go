package taint

import (
	"slices"
	"testing"
)

// A recursion that returns its parameter or a part of it keeps both flows: the element of the whole parameter does not stand
// for that of the part when it keeps the shape (testdata/go/cases/wholepart). With more parts than an output holds, they are
// merged into a whole without a shape, which does stand for them, so the rounds still end (testdata/go/cases/wholepartwide).
// A recursion into three child fields makes parts below parts: those are dropped, so the whole keeps its shape and a field
// that nothing was written to is not reported (testdata/go/cases/wholeparttree).
// Outside a call cycle no part is dropped before the merge (testdata/go/cases/wholepartown).
func TestAKeptWholeDoesNotAbsorbAPart(t *testing.T) {
	checkCase(t, "wholepart")
	checkCase(t, "wholepartwide")
	checkCase(t, "wholeparttree")
	checkCase(t, "wholepartown")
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
		if again := joinSummaries(j, sum("/L", true)); again.Sig != joinSummaries(j, j).Sig {
			t.Errorf("whole with KeepShape %v: a second join changes the summary", c.keep)
		}
	}
}

// A join of a kept-shape whole drops a part that is goes further down than another part, and no other part.
func TestJoinDropsARepeatedPart(t *testing.T) {
	sum := func(paths ...string) *Summary {
		o := Output{Kind: OutResult}
		for _, p := range paths {
			o.Elems = append(o.Elems, OutElem{E: ParamElem(0, p), KeepShape: true})
		}
		return &Summary{Func: "m.f", Outputs: []Output{o}}
	}
	var got []string
	for _, oe := range joinSummaries(sum("", "/Lo"), sum("/Lo/Eq", "/Eq/Hi")).Outputs[0].Elems {
		got = append(got, oe.E.Path())
	}
	if want := []string{"", "/Eq/Hi", "/Lo"}; !slices.Equal(got, want) {
		t.Errorf("paths %q, want %q", got, want)
	}
}
