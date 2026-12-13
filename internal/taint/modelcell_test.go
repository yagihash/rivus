package taint

import "testing"

// What a model writes into a cell of a container through a pointer to its variable (`PutCellPtr(&m, v)` with `to: arg0[]`)
// is read after the variable is moved, assigned or read (testdata/go/cases/modelcell).
func TestModelCellWriteThroughPointer(t *testing.T) { checkCase(t, "modelcell") }
