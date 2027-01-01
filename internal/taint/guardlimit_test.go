package taint

import (
	"slices"
	"strings"
	"testing"
)

// Over the limit of guards the ones of the branches are left out and the ones of the calls through an interface stay
// (testdata/go/cases/guardlimit), so a flow still reaches only the implementation that its caller gave.
func TestDispatchGuardsStayOverTheLimit(t *testing.T) {
	res, _ := runCase(t, "guardlimit")
	marker := func(snippet, key string) string {
		_, m, _ := strings.Cut(snippet, "// "+key+":")
		return strings.TrimSpace(m)
	}
	var got []string
	for _, f := range res.Findings {
		if from := marker(f.Source.Snippet, "from"); from != "" {
			got = append(got, from+">"+marker(f.Sink.Snippet, "to"))
		}
	}
	slices.Sort(got)
	want := []string{
		"across1>k1", "across2>k2",
		"either>k1", "either>k2",
		"here1>k1", "here2>k2",
	}
	if !slices.Equal(got, want) {
		t.Errorf("flows %v, want %v", got, want)
	}
}

// The guards of a function analysed with the constants of one call can be too many where those of the function alone are
// not (spec.go): that analysis says so too.
func TestGuardLimitOfASpecializedAnalysisIsNoted(t *testing.T) {
	res, _ := runCase(t, "guardlimit")
	limited := guardLimitFunctions(res)
	for fn := range limited {
		if strings.HasSuffix(fn, "guardlimit.pick") {
			return
		}
	}
	t.Errorf("no guard_limit note for pick: %v", limited)
}

// What capGuards leaves of the guards of a flow: all up to the limit, and over it the ones of the calls only, at most
// as many as the limit, first those that a caller can still decide.
func TestCapGuards(t *testing.T) {
	branch := func(n int) Guard { return Guard{Func: "f", block: n} }
	open := func(n int) Guard { return Guard{Func: "f", block: n, disp: &dispatchSpec{recv: "T"}} }
	given := func(n int) Guard {
		g := open(n)
		g.Call = &GuardCall{}
		return g
	}
	cases := []struct {
		name string
		over bool
		in   []Guard
		want []Guard
		cut  bool
	}{
		{"at the limit: all", false, []Guard{branch(1), branch(2), branch(3), open(4)}, []Guard{branch(1), branch(2), branch(3), open(4)}, false},
		{"one over: the branches are left out", false, []Guard{branch(1), branch(2), branch(3), open(4), given(5)}, []Guard{open(4), given(5)}, true},
		{"cut before: the branches are left out", true, []Guard{branch(1), open(2)}, []Guard{open(2)}, true},
		{"branches only: none", true, []Guard{branch(1)}, nil, true},
		{"calls only over the limit", false, []Guard{given(1), open(2), open(3), open(4), open(5)}, []Guard{open(2), open(3), open(4), open(5)}, true},
		{"the ones of a caller are dropped first", false, []Guard{given(1), given(2), open(6), open(7), open(8)}, []Guard{given(1), open(6), open(7), open(8)}, true},
	}
	for _, c := range cases {
		got, cut := capGuards(c.over, c.in)
		if cut != c.cut || !sameGuards(got, c.want) {
			t.Errorf("%s: got %v (cut %v), want %v (cut %v)", c.name, guardKeys(got), cut, guardKeys(c.want), c.cut)
		}
	}
}
