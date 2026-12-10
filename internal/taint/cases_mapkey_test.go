package taint

import (
	"sort"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// The value of a constant integer key of a map that the function makes and keeps to itself has a cell of its own
// (testdata/go/cases/mapkey, internal/frontend/goir/mapelem.go): a function whose name ends in F has a flow found with no
// container_element_imprecision, one that ends in U has one found with it (the cells cannot tell what happens to the key), and
// one that ends in C has none.
func TestCaseMapKey(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/mapkey/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	st := prog.sites(rules)
	got := map[string]string{} // the function of the source: "F" (no note of the elements) or "U"
	for _, f := range prog.engine(st, rules, DefaultOptions()).Run().Findings {
		name := f.Source.Func[strings.LastIndex(f.Source.Func, ".")+1:]
		k := "F"
		for _, u := range f.Uncertainties {
			if u.Kind == KindContainerImprecision {
				k = "U"
			}
		}
		if got[name] != "U" {
			got[name] = k
		}
	}
	var names []string
	for n := range got {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if strings.HasSuffix(n, "C") {
			t.Errorf("%s: a flow that is not there is reported", n)
		}
	}
	for _, n := range []string{"KeyF", "StoreF", "CommaOkF", "DeleteOtherF", "BranchF", "OverwriteBranchF", "VariableKeyF", "DeleteRestF", "DeleteAfterReadF", "DeleteRewriteF", "ReadBeforeLoopF"} {
		if got[n] != "F" {
			t.Errorf("%s: want a finding with no container_element_imprecision, got %q (found: %v)", n, got[n], names)
		}
	}
	for _, n := range []string{"DynamicReadU", "RangeU", "OverwriteU", "ReadBeforeU", "DynamicWriteU", "CalleeU", "GivenU", "BothBranchesU", "FreshMapU", "DeleteBranchU", "DeleteLoopU", "DeleteDynamicU", "DeferredDeleteU"} {
		if got[n] != "U" {
			t.Errorf("%s: want a finding with container_element_imprecision, got %q (found: %v)", n, got[n], names)
		}
	}
}

// A function the order is not looked at in (here: too many blocks) does not take a deleted key out of its cell, so the read
// of it finds the value; it says that the elements are not told apart, and never reports it with no note (nodelete.go).
func TestCaseMapKeyDeleteWithoutOrder(t *testing.T) {
	old := maxOrderBlocks
	maxOrderBlocks = 0
	defer func() { maxOrderBlocks = old }()
	prog := loadIR(t, testutil.Testdata(), "./cases/mapkey/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	st := prog.sites(rules)
	seen := map[string]bool{}
	for _, f := range prog.engine(st, rules, DefaultOptions()).Run().Findings {
		name := f.Source.Func[strings.LastIndex(f.Source.Func, ".")+1:]
		if !strings.HasPrefix(name, "Delete") && !strings.HasPrefix(name, "Deferred") {
			continue
		}
		seen[name] = true
		noted := false
		for _, u := range f.Uncertainties {
			noted = noted || u.Kind == KindContainerImprecision
		}
		if !noted {
			t.Errorf("%s: a flow through a deleted key with no container_element_imprecision", name)
		}
	}
	if !seen["DeleteRestC"] {
		t.Errorf("DeleteRestC: the read of the deleted key finds nothing: the cell was read as before (found: %v)", seen)
	}
}

// `m[k]++` and `m[k] -= 1` are not an update that writes over the key (carriesLookup): the number of the source is in the key
// with no note of the elements, as it is read after them.
func TestCaseMapKeyIncrement(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/mapkey/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	st := prog.sites(rules)
	opts := DefaultOptions()
	opts.NumericTaint = true
	got := map[string]string{}
	for _, f := range prog.engine(st, rules, opts).Run().Findings {
		name := f.Source.Func[strings.LastIndex(f.Source.Func, ".")+1:]
		if !strings.HasPrefix(name, "Inc") {
			continue
		}
		k := "F"
		for _, u := range f.Uncertainties {
			if u.Kind == KindContainerImprecision {
				k = "U"
			}
		}
		if got[name] != "U" {
			got[name] = k
		}
	}
	if _, ok := got["IncOtherC"]; ok {
		t.Errorf("IncOtherC: a flow that is not there is reported")
	}
	for _, n := range []string{"IncF", "IncTwiceF"} {
		if got[n] != "F" {
			t.Errorf("%s: want a finding with no container_element_imprecision, got %q", n, got[n])
		}
	}
	for _, n := range []string{"IncAfterWriteU", "IncByVariableU"} {
		if got[n] == "F" {
			t.Errorf("%s: a finding with no container_element_imprecision", n)
		}
	}
}

// In a function the order is not looked at in, a read of a map that has no delete keeps its cells while the function has another
// map with a delete (mayBeDeletedMap): UntouchedKeyF finds the key that holds the source with no note, and UntouchedOtherKeyC does not
// find the other key. Were every read of such a function taken to read any element, the second would be found.
func TestCaseMapKeyUntouchedMapWithoutOrder(t *testing.T) {
	old := maxOrderBlocks
	maxOrderBlocks = 0
	defer func() { maxOrderBlocks = old }()
	prog := loadIR(t, testutil.Testdata(), "./cases/mapkey/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	st := prog.sites(rules)
	got := map[string]string{}
	for _, f := range prog.engine(st, rules, DefaultOptions()).Run().Findings {
		name := f.Source.Func[strings.LastIndex(f.Source.Func, ".")+1:]
		if !strings.HasPrefix(name, "Untouched") {
			continue
		}
		k := "F"
		for _, u := range f.Uncertainties {
			if u.Kind == KindContainerImprecision {
				k = "U"
			}
		}
		if got[name] != "U" {
			got[name] = k
		}
	}
	if _, ok := got["UntouchedOtherKeyC"]; ok {
		t.Errorf("UntouchedOtherKeyC: the map with no delete was read as any element (a flow that is not there is reported)")
	}
	if got["UntouchedKeyF"] != "F" {
		t.Errorf("UntouchedKeyF: want a finding with no container_element_imprecision, got %q", got["UntouchedKeyF"])
	}
}
