package taint

import "testing"

// A function value whose origin is known narrows the candidates of the call in a wrapper's closure; one that goes through
// a place whose writes are not followed keeps them all. So every flow that happens is found (the expectations of the case),
// and only the callers with a known origin are exact: the others also reach functions that they never call.
func TestFuncOriginNarrowsOnlyKnownOrigins(t *testing.T) {
	res, _ := runCase(t, "funcorigin")
	exp := readExpectations(t, "cases/funcorigin")
	want := exp.pairs()
	got := map[string]bool{}
	bySource := map[line]int{}
	for _, f := range res.Findings {
		src := line{f.Source.Position.File, f.Source.Position.Line}
		got[pairKey(src, line{f.Sink.Position.File, f.Sink.Position.Line})] = true
		bySource[src]++
	}
	for k := range want {
		if !got[k] {
			t.Errorf("missing finding: %s", k)
		}
	}
	for _, name := range []string{"keepA", "keepB"} {
		for _, src := range exp.sources[name] {
			if n := bySource[src]; n != 1 {
				t.Errorf("%s: %d findings from its source, want only its own", name, n)
			}
		}
	}
}
