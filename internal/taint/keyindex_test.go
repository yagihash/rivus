package taint

import "testing"

// The elements of a slice that a linear search finds by a key have a cell for each constant key (testdata/go/cases/keyindex).
func TestKeyIndexCells(t *testing.T) { checkCase(t, "keyindex") }

// A key field that is written through the address of an element taken first gives the cells up as `X[i].k = ..` does; a write by a
// method of the element is not seen (not fixed here) (testdata/go/cases/keyindexaddr).
func TestKeyIndexKeyWriteForms(t *testing.T) { checkCase(t, "keyindexaddr") }
