package taint

import "testing"

// A recursion that returns its parameter or a part of it keeps both flows: the element of the whole parameter does not stand
// for that of the part when it keeps the shape (testdata/go/cases/wholepart). With more parts than an output holds, they are
// merged into a whole without a shape, which does stand for them, so the rounds still end (testdata/go/cases/wholepartwide).
func TestAKeptWholeDoesNotAbsorbAPart(t *testing.T) {
	checkCase(t, "wholepart")
	checkCase(t, "wholepartwide")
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
