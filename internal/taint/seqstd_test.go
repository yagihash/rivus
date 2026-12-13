package taint

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/frontend/goir"
	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/testutil"
)

// runCaseDeps is runCase as `rivus analyze` reads the code: the dependencies, the standard library's included, are read
// (runCase does not read them, so the iterators of maps and slices have no body there).
func runCaseDeps(t testing.TB, name string) *Result {
	t.Helper()
	opts := gossa.Options{NaiveForm: true, WithLifted: true, Deps: true, OnLifted: goir.LiftedTable}
	p, err := gossa.Load(testutil.Testdata(), []string{"./cases/" + name + "/..."}, opts)
	if err != nil {
		t.Fatal(err)
	}
	irp, err := goir.Extract(p, goir.Options{All: true})
	if err != nil {
		t.Fatal(err)
	}
	g, err := sg.Build(ir.MemSource(irp))
	if err != nil {
		t.Fatal(err)
	}
	l := &loaded{gossa: p, ir: irp, texts: goir.NewTexts(p), sg: g}
	rules := testutil.Rules(t)
	rules.Expand(p, 0)
	return l.engine(l.sites(rules), rules, DefaultOptions()).Run()
}

// An iter.Seq that the standard library makes (maps.Keys, maps.Values) and another function of it reads (slices.Sorted,
// slices.Collect) is called, as seq(yield), in a dependency that the closure's captured map does not reach: the flows
// from the map to the result are missed and the run says nothing. This pins the state before the fix (the cause is in
// the comment of testdata/go/cases/seqstd); the fix of the captured values turns SortedKeys and SortedValues into findings, and leaves CollectValuesPtr missed (a different cause: see the comment of the case).
func TestStdSeqReadInStdIsSilentToday(t *testing.T) {
	res := runCaseDeps(t, "seqstd")
	for _, f := range res.Findings {
		t.Errorf("finding %s -> %s: the flow is missed today, and this test is for the fix to change", f.Source.Func, f.Sink.Func)
	}
	for _, u := range res.Uncertainties {
		if strings.Contains(u.Func, "seqstd") || strings.HasPrefix(u.Func, "maps.") || strings.HasPrefix(u.Func, "slices.") {
			t.Errorf("uncertainty %s on %s: the miss is silent today", u.Kind, u.Func)
		}
	}
}

// A range of the project over maps.Keys makes the closure reached and the flow is found; the closure that the standard
// library made carries the capture_unbound note.
func TestStdSeqReadByRangeIsFound(t *testing.T) {
	res := runCaseDeps(t, "seqstdrange")
	n := 0
	for _, f := range res.Findings {
		if strings.Contains(f.Sink.Func, "seqstdrange.RangeKeys") {
			n++
		}
	}
	if n != 1 {
		t.Errorf("findings into RangeKeys = %d, want 1", n)
	}
	noted := false
	for _, u := range res.Uncertainties {
		if u.Kind == KindDepthLimit && strings.HasPrefix(u.Func, "maps.Keys") && strings.Contains(u.Detail, "capture_unbound") {
			noted = true
		}
	}
	if !noted {
		t.Error("want a capture_unbound note on the closure of maps.Keys")
	}
}
