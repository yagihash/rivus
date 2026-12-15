package taint

import "testing"

// An alias of the cells (`arg0[]`) of an argument that is a slice, not a map (testdata/go/cases/aliascellslice).
func TestAliasCellOfSlice(t *testing.T) { checkCase(t, "aliascellslice") }
