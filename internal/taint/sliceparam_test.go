package taint

import "testing"

// A function that adds a record to a slice it was given keeps the fields of the record apart (testdata/go/cases/sliceparam).
func TestSliceParamFieldsKept(t *testing.T) { checkCase(t, "sliceparam") }
