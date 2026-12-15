package taint

import "testing"

// The elements of a slice that a linear search finds by a key have a cell for each constant key (testdata/go/cases/keyindex).
func TestKeyIndexCells(t *testing.T) { checkCase(t, "keyindex") }

// A key field that is written through the address of an element taken first, or by a method of the element with a pointer receiver
// (or a function given the address), gives the cells up as `X[i].k = ..` does (testdata/go/cases/keyindexaddr).
func TestKeyIndexKeyWriteForms(t *testing.T) { checkCase(t, "keyindexaddr") }
