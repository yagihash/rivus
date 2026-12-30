package taint

import (
	"strings"
	"testing"
)

// A field of an element of a slice that a literal made keeps apart from the other fields when a getter hands the slice
// back (testdata/go/cases/litgetter). Elements without fields have nothing to keep apart: they are handed back without
// the note that the elements are not told apart (StringF).
func TestLiteralSliceThroughGetter(t *testing.T) {
	checkCase(t, "litgetter")
	res, _ := runCase(t, "litgetter")
	found := false
	for _, f := range res.Findings {
		if !strings.HasSuffix(f.Source.Func, ".StringF") {
			continue
		}
		found = true
		for _, u := range f.Uncertainties {
			if u.Kind == KindContainerImprecision {
				t.Errorf("StringF has the note %s", u.Kind)
			}
		}
	}
	if !found {
		t.Error("no finding of StringF")
	}
}
