package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// The summaries that a run keeps, also those of the analyses with function values given, have no large room to spare in
// their columns of outputs and of elements.
func TestSummaryColumnsHaveNoLargeSpareRoom(t *testing.T) {
	rules := testutil.Rules(t)
	l := loadIR(t, testutil.Testdata(), "./cases/...")
	e := l.engine(l.sites(rules), rules, DefaultOptions())
	e.Run()

	var sums []*Summary
	for _, s := range e.summaries {
		sums = append(sums, s)
	}
	if len(e.specs) == 0 {
		t.Fatal("no analysis with function values given")
	}
	for _, s := range e.specs {
		sums = append(sums, s.sum)
	}
	columns := 0
	check := func(fn, what string, n, c int) {
		columns++
		if c-n > n/8 {
			t.Errorf("%s: %s: %d of capacity %d", fn, what, n, c)
		}
	}
	for _, s := range sums {
		check(s.Func, "outputs", len(s.Outputs), cap(s.Outputs))
		for _, o := range s.Outputs {
			check(s.Func, "elements of "+o.Kind+" "+o.Path, len(o.Elems), cap(o.Elems))
		}
	}
	if columns == len(sums) {
		t.Fatal("no summary has an output")
	}
}
