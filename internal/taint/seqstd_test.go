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

func sinkLines(res *Result) map[string]int {
	n := map[string]int{}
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
	// the value written through the element that slices.Collect gives back does not reach the map: the call gives a copy of
	// the elements, and a returned pointer is not followed back to where it was taken from. The miss is said at the store.
	if got["CollectValuesPtr"] != 0 {
		t.Errorf("findings into CollectValuesPtr = %d: the fix of this miss is to change this test", got["CollectValuesPtr"])
	}
}

// The miss of CollectValuesPtr is not silent: the write through the element that the call returned has a note.
func TestStdSeqCollectValuesPtrIsNoted(t *testing.T) {
	res := runCaseDeps(t, "seqstd")
	n := 0
	for _, u := range res.Uncertainties {
		if u.Detail == elemPtrStoreDetail && strings.HasSuffix(u.Func, ".CollectValuesPtr") {
			n++
		}
	}
	if n != 1 {
		t.Errorf("notes at the write in CollectValuesPtr = %d, want 1", n)
	}
}

// The key and the value of a map stay apart through the closure of maps.Keys and maps.Values: the control rows maps_ks_b and
// maps_values_key (the value is the source and the key is read, and the other way round) have no finding.
func TestStdSeqControlsHaveNoFinding(t *testing.T) {
	got := sinkLines(runCaseDeps(t, "seqstd"))
	for _, name := range []string{"SortedKeysOfValue", "SortedValuesOfKey"} {
		if got[name] != 0 {
			t.Errorf("findings into %s = %d, want 0", name, got[name])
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

// Two functions range over maps.Keys, which shares one closure body: the flow of the map with the source is told as a
// finding into its own function only, never into the sink of the function whose map is clean.
func TestStdSeqSharedClosureKeepsSinkApart(t *testing.T) {
	got := sinkLines(runCaseDeps(t, "seqstdshared"))
	if n := got["Tainted"] + got["Tainted$1"]; n != 1 {
		t.Errorf("findings into Tainted = %d, want 1", n)
	}
	if n := got["Clean"] + got["Clean$1"]; n != 0 {
		t.Errorf("findings into Clean = %d, want 0", n)
	}
}

// The key type of a package whose path has a dot in it (seqstddot): slices.Sorted over maps.Keys is found, and the control
// (the value is the source) is not.
func TestStdSeqReadWithDottedPackagePath(t *testing.T) {
	res := runCaseDeps(t, "seqstddot")
	got := sinkLines(res)
	if got["SortedKeys"] != 1 {
		t.Errorf("findings into SortedKeys = %d, want 1", got["SortedKeys"])
	}
	if got["SortedKeysOfValue"] != 0 {
		t.Errorf("findings into SortedKeysOfValue = %d, want 0", got["SortedKeysOfValue"])
	}
}
