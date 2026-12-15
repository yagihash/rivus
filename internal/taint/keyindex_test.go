package taint

import "testing"

// The elements of a slice that a linear search finds by a key have a cell for each constant key (testdata/go/cases/keyindex).
func TestKeyIndexCells(t *testing.T) { checkCase(t, "keyindex") }
