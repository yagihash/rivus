package taint

import "testing"

// The record of a slice that is filled through several calls, and scanned by a method, keeps its fields apart
// (testdata/go/cases/slicelayers).
func TestSliceLayersFieldsKept(t *testing.T) { checkCase(t, "slicelayers") }
