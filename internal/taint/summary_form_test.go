package taint

import (
	"slices"
	"strconv"
	"testing"
)

// outputsOf makes a summary with one result output per key path, each with the given elements.
func outputsOf(paths []string, elems ...OutElem) *Summary {
	sum := &Summary{Func: "m.f"}
	for _, p := range paths {
		sum.Outputs = append(sum.Outputs, Output{Kind: OutResult, Path: p, Elems: slices.Clone(elems)})
	}
	return sum
}

func elemPaths(o Output) []string {
	var got []string
	for _, oe := range o.Elems {
		got = append(got, oe.E.Path())
	}
	return got
}

// A first summary has the form that a join gives it: a part under a flat whole is gone at once, and stays when the whole
// is under another condition.
func TestAFirstSummaryHasTheFormOfAJoin(t *testing.T) {
	cond := []Guard{{}}
	for _, c := range []struct {
		name        string
		whole, part []Guard
		want        []string
	}{
		{"no condition", nil, nil, []string{""}},
		{"the whole under none", nil, cond, []string{""}},
		{"the part under none", cond, nil, []string{"", "/L"}},
	} {
		cur := outputsOf([]string{""}, OutElem{E: ParamElem(0, ""), Guards: c.whole}, OutElem{E: ParamElem(0, "/L"), KeepShape: true, Guards: c.part})
		if got := elemPaths(joinSummaries(nil, cur).Outputs[0]); !slices.Equal(got, c.want) {
			t.Errorf("%s: paths %q, want %q", c.name, got, c.want)
		}
	}
}

// The outputs stay in the order in which they were made: a caller applies them in it. New ones come after.
func TestAJoinKeepsTheOrderOfTheOutputs(t *testing.T) {
	order := func(s *Summary) []string {
		var got []string
		for _, o := range s.Outputs {
			got = append(got, o.Path)
		}
		return got
	}
	e := OutElem{E: ParamElem(0, "")}
	first := joinSummaries(nil, outputsOf([]string{"/b", "/a"}, e))
	if got, want := order(first), []string{"/b", "/a"}; !slices.Equal(got, want) {
		t.Errorf("first summary: %q, want %q", got, want)
	}
	if got, want := order(joinSummaries(first, outputsOf([]string{"/0", "/a"}, e))), []string{"/b", "/a", "/0"}; !slices.Equal(got, want) {
		t.Errorf("after a join: %q, want %q", got, want)
	}
}

// What a join drops as a repeated part, on the first summary as on a later one: a part below another part, when the whole
// keeps the shape under no condition or the same one. The condition of the shorter part is not looked at (dropRepeatedParts).
func TestRepeatedPartsOfAFirstSummary(t *testing.T) {
	cond := []Guard{{}}
	var fill []OutElem
	for i := range maxOutElems {
		fill = append(fill, OutElem{E: ParamElem(1, "/F"+strconv.Itoa(i)), KeepShape: true})
	}
	for _, c := range []struct {
		name                string
		whole, short, below []Guard
		dropped             bool
	}{
		{"no condition", nil, nil, nil, true},
		{"the shorter part under a condition", nil, cond, nil, true},
		{"the whole under another condition", cond, nil, nil, false},
		{"the whole under the same condition", cond, nil, cond, true},
	} {
		elems := append([]OutElem{
			{E: ParamElem(0, ""), KeepShape: true, Guards: c.whole},
			{E: ParamElem(0, "/Lo"), KeepShape: true, Guards: c.short},
			{E: ParamElem(0, "/Lo/Eq"), KeepShape: true, Guards: c.below},
		}, fill...)
		got := joinSummaries(nil, outputsOf([]string{""}, elems...)).Outputs[0]
		// an output that stays over maxOutElems is widened, which merges the part into the whole: not a drop
		if got.Trimmed != c.dropped {
			t.Errorf("%s: trimmed %v, want %v (paths %q)", c.name, got.Trimmed, c.dropped, elemPaths(got))
		}
	}
}

// A join that widens an output leaves its elements in the order a later join gives them.
func TestAJoinThatWidensIsAFixedPoint(t *testing.T) {
	half := func(prefix string) *Summary {
		var elems []OutElem
		for i := range maxOutElems/2 + 4 {
			elems = append(elems, OutElem{E: ParamElem(0, prefix+strconv.Itoa(i))})
		}
		return outputsOf([]string{""}, elems...)
	}
	j := joinSummaries(half("/cap:X:0/f"), half("/z"))
	if !j.Outputs[0].Widened {
		t.Fatalf("the join did not widen: %q", elemPaths(j.Outputs[0]))
	}
	if diff := joinChanges(j); len(diff) > 0 {
		t.Errorf("a second join changes %v: %q then %q", diff, elemPaths(j.Outputs[0]), elemPaths(joinSummaries(j, j).Outputs[0]))
	}
}
