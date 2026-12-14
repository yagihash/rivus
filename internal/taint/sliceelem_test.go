package taint

import "testing"

// A slice of records that crosses a call keeps the fields of its elements apart (testdata/go/cases/sliceelem).
func TestSliceElemFieldsKept(t *testing.T) { checkCase(t, "sliceelem") }
