package taint

import (
	"strings"
	"testing"
)

// A model that writes to a cell of the result (`to: "result[]"`, `to: "result[k]"`) puts the cells of a copied map where they
// were: the keys stay keys and the values stay values (testdata/go/cases/cellresult).
func TestModelWritesToCellOfResult(t *testing.T) { checkCase(t, "cellresult") }

// A copy that writes a cell to the same kind of cell keeps the elements apart, so its finding does not say that they are not told
// apart (container_element_imprecision). A cell written to a cell of another kind, or what is not a cell written to a cell, does.
func TestCellCopyHasNoContainerNote(t *testing.T) {
	res, _ := runCase(t, "cellresult")
	seen := map[string]bool{}
	for _, f := range res.Findings {
		fn := f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]
		seen[fn] = true
		has := false
		for _, u := range f.Uncertainties {
			// the note of the call itself: the hops of the map literal and of the range have theirs in any case
			if u.Kind == KindContainerImprecision && (strings.Contains(u.Snippet, ":= lib.") || strings.Contains(u.Snippet, ":= maps.")) {
				has = true
			}
		}
		want := fn == "ValueToKey" || fn == "WholeToValue"
		if has != want {
			t.Errorf("%s: container_element_imprecision = %v, want %v", fn, has, want)
		}
	}
	for _, fn := range []string{"CopyValue", "CopyKey", "CloneValue", "CloneKey", "ValueToKey", "WholeToValue"} {
		if !seen[fn] {
			t.Errorf("%s: no finding", fn)
		}
	}
}
