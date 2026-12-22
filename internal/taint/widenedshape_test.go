package taint

import "testing"

// An element that widen merged out of the parts of a parameter has no shape: what is below a part is not put at the
// place that the part had in the argument (testdata/go/cases/widenedshape).
func TestWidenedOutputHasNoShape(t *testing.T) { checkCase(t, "widenedshape") }
