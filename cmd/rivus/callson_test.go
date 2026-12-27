package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// A row of calls with on calls the method of the operand that it names (testdata/go/cases/callson): {Self} is the type
// whose method is called, with and without a suffix to take away, a library that asks its argument for its value and
// one that runs a hook, given directly and through a parameter of the interface. A name that no method has is not
// called, and is counted in the summary.
func TestCallsOnMethodOfOperandGo(t *testing.T) {
	t.Skip("a calls row of a model file has no key yet for on and self_strip_suffix (testdata/*/cases/callson/rules.yaml)")
	t.Parallel()
	var rep report.Report
	rivusJSON(t, &rep, "analyze", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-rules", "cases/callson/rules.yaml", "./cases/callson")
	got := map[string]bool{}
	for _, f := range rep.Findings {
		got[f.Source.Func[strings.LastIndex(f.Source.Func, ".")+1:]] = true
	}
	var names []string
	for n := range got {
		names = append(names, n)
	}
	slices.Sort(names)
	want := []string{"Dynamic", "Hooked", "Registered", "Stripped", "Unsuffixed", "Validated", "Whole"}
	if !slices.Equal(names, want) {
		t.Errorf("findings start in %v, want %v", names, want)
	}
	c := rep.Summary.CallsOnUnresolved
	if c == nil {
		t.Fatal("no summary.calls_on_unresolved")
	}
	var at []string
	for _, s := range c.Sites {
		at = append(at, s.Func[strings.LastIndex(s.Func, ".")+1:])
	}
	slices.Sort(at)
	if c.Count != 3 || !slices.Equal(at, []string{"Missing", "NoValue", "ValueOfPointerMethod"}) {
		t.Errorf("unresolved: %d at %v, want Missing, NoValue and ValueOfPointerMethod", c.Count, at)
	}
}

// The call graph has an edge to each method that the analysis calls by a row with on, in the index as in analyze -db.
func TestDriftGoCallsOn(t *testing.T) {
	t.Skip("a calls row of a model file has no key yet for on and self_strip_suffix (testdata/*/cases/callson/rules.yaml)")
	t.Parallel()
	driftWant(t, driftGo(t, driftAbs(t, "testdata", "go"), "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-rules", "cases/callson/rules.yaml", "./cases/callson"), nil)
}

// The same for Dart (testdata/dart/cases/callson).
func TestDriftDartCallsOn(t *testing.T) {
	t.Skip("a calls row of a model file has no key yet for on and self_strip_suffix (testdata/*/cases/callson/rules.yaml)")
	t.Parallel()
	driftWant(t, driftDart(t, "callson"), nil)
}
