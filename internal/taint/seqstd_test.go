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

<<<<<<< HEAD
func sinkLines(res *Result) map[string]int {
	n := map[string]int{}
=======
// An iter.Seq that the standard library makes (maps.Keys, maps.Values) and another function of it reads (slices.Sorted,
// slices.Collect) is called, as seq(yield), in a dependency that the closure's captured map does not reach: the flows
// from the map to the result are missed and the run says nothing. This pins the state before the fix (the cause is in
// the comment of testdata/go/cases/seqstd); the fix of the captured values turns SortedKeys and SortedValues into findings, and leaves CollectValuesPtr missed (a different cause: see the comment of the case).
func TestStdSeqReadInStdIsSilentToday(t *testing.T) {
	res := runCaseDeps(t, "seqstd")
>>>>>>> cage/00481-fearless-urchin/1
	for _, f := range res.Findings {
		n[f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]]++
	}
	return n
}

// An iter.Seq that the standard library makes (maps.Keys, maps.Values) and another function of it reads (slices.Sorted)
// carries the map that the closure captured, so the flow from the map to the result is found.
func TestStdSeqReadInStdIsFound(t *testing.T) {
	got := sinkLines(runCaseDeps(t, "seqstd"))
	for _, name := range []string{"SortedKeys", "SortedValues"} {
		if got[name] != 1 {
			t.Errorf("findings into %s = %d, want 1", name, got[name])
		}
	}
	// the value written through the element that slices.Collect gives back does not reach the map yet: a different cause,
	// and the miss is still silent
	if got["CollectValuesPtr"] != 0 {
		t.Errorf("findings into CollectValuesPtr = %d: the fix of this miss is to change this test", got["CollectValuesPtr"])
	}
}

// The key and the value of a map are mixed when the map goes through a function (a summary): the control rows
// maps_ks_b and maps_values_key (the value is the source and the key is read, and the other way round) are false
// positives, with the notes of the container elements. A fix of that makes this test fail.
func TestStdSeqControlsAreKnownFalsePositives(t *testing.T) {
	got := sinkLines(runCaseDeps(t, "seqstd"))
	for _, name := range []string{"SortedKeysOfValue", "SortedValuesOfKey"} {
		if got[name] != 1 {
			t.Errorf("findings into %s = %d, want 1 (the known false positive)", name, got[name])
		}
	}
}

// A range of the project over maps.Keys finds the flow too.
func TestStdSeqReadByRangeIsFound(t *testing.T) {
	res := runCaseDeps(t, "seqstdrange")
	if n := sinkLines(res)["RangeKeys$1"] + sinkLines(res)["RangeKeys"]; n != 1 {
		t.Errorf("findings into RangeKeys = %d, want 1", n)
	}
}
