package taint

import "testing"

// The value of a map under a constant key is a cell of its own (testdata/go/cases/mapconstkey).
func TestMapConstKeyCells(t *testing.T) { checkCase(t, "mapconstkey") }
