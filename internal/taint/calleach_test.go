package taint

import "testing"

// A row of calls that hands an element to a function reads and writes the fields of an element that is a reference, as a
// loop over the container does (testdata/go/cases/calleach).
func TestCallRowElementFields(t *testing.T) { checkCase(t, "calleach") }
