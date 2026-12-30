package taint

import "testing"

// A side of a branch that no store of the field can take reaches no sink; a field that may be written where no store is seen
// keeps both (testdata/go/cases/fieldbranch, and fieldbranchmain for a program).
func TestABranchOnAFieldThatOnlyHoldsConstants(t *testing.T) {
	for _, name := range []string{"fieldbranch", "fieldbranchmain"} {
		t.Run(name, func(t *testing.T) { checkCase(t, name) })
	}
}
