package taint

import (
	"sort"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// len and cap copy the taint of the argument to the number with its structure (the paths below it), not flattened. A number has no paths of
// its own, so every read of it collects everything below its root: the structure never changes what is found. This pins the findings that
// this gives, for len and for cap alike: the number that holds the input (in a field of an element, in a map) is found, and a clean field
// next to the number and a text that holds no input are not. (It does not compare with a run that flattens: the findings are fixed here.)
func TestLenAndCapFindingsAreFixed(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/lenshape/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	st := prog.sites(rules)
	opts := DefaultOptions()
	opts.NumericTaint = true
	var got []string
	for _, f := range prog.engine(st, rules, opts).Run().Findings {
		got = append(got, strings.TrimPrefix(f.Source.Func, "example.com/cases/cases/lenshape."))
	}
	sort.Strings(got)
	// one entry per finding (ViaMap has two sinks); the lines are not part of it: the property is which functions
	// carry a source to a sink once the lengths and capacities are followed as numbers
	want := []string{"CapNumberItself", "CapViaFieldOfElem", "NumberItself", "ViaFieldOfElem", "ViaMap", "ViaMap"}
	if len(got) != len(want) {
		t.Fatalf("findings %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("findings %v, want %v", got, want)
		}
	}
}
