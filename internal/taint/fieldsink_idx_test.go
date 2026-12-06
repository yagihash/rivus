package taint

import "testing"

// A sink field "[].SQL" (any element's SQL) is reached by the cell of each constant element ("[k]", elemidx.go): a
// composite literal with implicit or explicit constant keys, or elements written by a constant index, put the taint in
// "[k]/SQL", never in "[]/SQL".
func TestMatchPartsAnyElementReadsConstantElements(t *testing.T) {
	names := []string{"[]", "SQL"}
	for _, c := range []struct {
		rel  string
		kind partKind
	}{
		{"/[]/SQL", partBelow},
		{"/[0]/SQL", partBelow},
		{"/[1]/SQL", partBelow},
		{"/[12]/SQL", partBelow},
		{"/[1]/Params", partNone},
		{"/[1]", partAbove},
		{"/[~]/SQL", partNone}, // viewSeg is taken out by normPath before this
		{"/[1]/SQL/*", partBelow},
	} {
		if kind, _ := matchParts(names, c.rel); kind != c.kind {
			t.Errorf("matchParts(%v, %q) = %v; want %v", names, c.rel, kind, c.kind)
		}
	}
}
