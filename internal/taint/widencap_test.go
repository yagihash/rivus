package taint

import (
	"slices"
	"testing"
)

// What a closure captured by way of a captured closure reaches the sink, also when a summary has more such values than
// it holds elements apart.
func TestCapturedOfCapturedClosuresSurvivesWiden(t *testing.T) { checkCase(t, "capwide") }

// Under and over the limit, by the steps of the captured values: widen merges a part only into the last such step above
// it, so what stays reads it. Joined with the next summary, which has the parts again (a recursion), the output comes to
// rest.
func TestWidenByCapturedSteps(t *testing.T) {
	const x, y = "/cap:X:0", "/cap:Y:0"
	for _, c := range []struct {
		name string
		part func(i string) string
		into string // the one element that the parts are merged into over the limit; "" : they stay apart
	}{
		{"field below a step", func(i string) string { return x + "/a" + i }, x},
		{"steps below a step", func(i string) string { return x + "/cap:Y" + i + ":0" }, ""},
		{"fields below two steps", func(i string) string { return x + y + "/a" + i }, x + y},
		{"a step below fields", func(i string) string { return x + "/a" + i + y }, ""},
	} {
		for _, n := range []int{maxOutElems, maxOutElems + 1} {
			var list []OutElem
			var parts []string
			for i := range n {
				parts = append(parts, c.part(itoa(i)))
				list = append(list, OutElem{E: ParamElem(0, parts[i])})
			}
			want, merges := sorted(parts), n > maxOutElems && c.into != ""
			if merges {
				want = []string{c.into}
			}
			got, merged, _ := widen(list, false, false, 0)
			if paths := pathsOf(got); merged != merges || !slices.Equal(paths, want) {
				t.Errorf("%s, %d parts: widen = %q (merged %v), want %q", c.name, n, paths, merged, want)
			}
			if merges && !(Output{Widened: true}).standsForMerged(got[0]) {
				t.Errorf("%s: the merged element has no out_widened note", c.name)
			}
			sum := func(es []OutElem) *Summary {
				return &Summary{Func: "m.f", Outputs: []Output{{Kind: OutResult, Elems: es}}}
			}
			j := joinSummaries(sum(got), sum(list))
			if again := joinSummaries(j, sum(list)); j.Sig != again.Sig {
				t.Errorf("%s, %d parts: the join does not settle: %q then %q", c.name, n, pathsOf(j.Outputs[0].Elems), pathsOf(again.Outputs[0].Elems))
			}
		}
	}
}

func pathsOf(list []OutElem) []string {
	var out []string
	for _, oe := range list {
		out = append(out, oe.E.Path())
	}
	return sorted(out)
}

func sorted(s []string) []string { return slices.Sorted(slices.Values(s)) }
