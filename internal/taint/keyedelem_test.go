package taint

import "testing"

// The elements of a slice that a branch tells apart by a constant in a key field have a cell for each constant
// (testdata/go/cases/keyedelem).
func TestKeyedElemCells(t *testing.T) { checkCase(t, "keyedelem") }
