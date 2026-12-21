package taint

import "testing"

// What a model writes into a cell of a container through a pointer to its variable (`PutCellPtr(&m, v)` with `to: arg0[]`)
// is read after the variable is moved, assigned or read (testdata/go/cases/modelcell).
func TestModelCellWriteThroughPointer(t *testing.T) { checkCase(t, "modelcell") }

// A model names a part of a value: what is written to `.value` is read back by a model that reads `.value`, and by no other part
// (testdata/go/cases/modelpart).
func TestModelNamedPart(t *testing.T) { checkCase(t, "modelpart") }

// A flow with `bare: true` does not read the named part, in the call and through the summary of a helper (testdata/go/cases/modelbare).
func TestModelBareRead(t *testing.T) { checkCase(t, "modelbare") }
