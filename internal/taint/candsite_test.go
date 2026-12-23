package taint

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/sg"
)

// wrappedCallModule is n callers that each hand another function, a closure over a value of the caller, through wrap to
// apply, which calls its parameter: the two calls of a function value have n candidates, and each analysis of them for a
// caller applies one.
func wrappedCallModule(n int) string {
	var b strings.Builder
	b.WriteString(`package zz

func apply(f func(string) string, s string) string { return f(s) }
func wrap(f func(string) string, s string) string  { return apply(f, s) }
`)
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "func c%d(p string) string { return wrap(func(s string) string { return s + p }, \"x\") }\n", i)
	}
	return b.String()
}

// The candidates that the calls of function values go over, and the elements of summaries gone over for captured values,
// grow as the program does, not as its square.
func TestValueCallWorkIsLinear(t *testing.T) {
	small := runGo(t, wrappedCallModule(20), emptyRules(), nil, 1).Stats
	large := runGo(t, wrappedCallModule(80), emptyRules(), nil, 1).Stats
	for _, c := range []struct {
		name         string
		small, large int64
	}{
		{"value_candidates_examined", small.ValueCandidatesExamined, large.ValueCandidatesExamined},
		{"capture_scan_elems", small.CaptureScanElems, large.CaptureScanElems},
	} {
		// 4 times the callers: about 4 times the work (16 times when it is the square)
		if c.small == 0 || c.large > 5*c.small {
			t.Errorf("%s: %d with 20 callers, %d with 80", c.name, c.small, c.large)
		}
	}
}

// What is made once and then shared is not changed afterwards: the sorted candidates of a call site, which its notes
// hold themselves, and the highest parameter of a summary. Run with -race too: the workers read them together.
func TestSharedCallDataStaysAsMade(t *testing.T) {
	l := loadModule(t, wrappedCallModule(30))
	opts := DefaultOptions()
	opts.Workers = 4
	e := l.engine(l.sites(emptyRules()), emptyRules(), opts)
	res := e.Run()

	sites := 0
	e.candSites.Range(func(k, v any) bool {
		sites++
		var want []string
		for _, c := range k.(*sg.Instr).Callee.ValueCands {
			want = append(want, string(c.ID))
		}
		slices.Sort(want)
		if got := v.(func() *candSite)().ids; !slices.Equal(got, want) {
			t.Errorf("candidates of a site changed: %v, want %v", got, want)
		}
		return true
	})
	if sites == 0 {
		t.Fatal("no call site of a function value")
	}
	notes := 0
	for _, u := range res.Uncertainties {
		if u.Kind == KindDynamicDispatch && len(u.Candidates) > 1 {
			notes++
			if !slices.IsSorted(u.Candidates) || len(slices.Compact(slices.Clone(u.Candidates))) != len(u.Candidates) {
				t.Errorf("candidates of a note: %v", u.Candidates)
			}
		}
	}
	if notes == 0 {
		t.Fatal("no note with candidates")
	}

	sums := 0
	check := func(sum *Summary) {
		if sum == nil {
			return
		}
		sums++
		e.usesCaptures(sum, 0) // makes it for a summary that no call applied
		if want, _ := highestParam(sum); sum.highestParam != want {
			t.Errorf("%s: highest parameter %d kept, %d now", sum.Func, sum.highestParam, want)
		}
	}
	for _, sum := range e.summaries {
		check(sum)
	}
	for _, s := range e.specs {
		check(s.sum)
	}
	if sums == 0 {
		t.Fatal("no summary")
	}
}

// sameList answers as slices.Equal, whether or not the two are one list.
func TestSameList(t *testing.T) {
	a := []string{"f", "g"}
	for _, c := range []struct {
		a, b []string
		want bool
	}{
		{nil, []string{}, true},
		{a, a, true},
		{a, slices.Clone(a), true},
		{a, a[:1], false},
		{a, []string{"f", "h"}, false},
	} {
		if got := sameList(c.a, c.b); got != c.want {
			t.Errorf("sameList(%v, %v) = %v", c.a, c.b, got)
		}
	}
}
