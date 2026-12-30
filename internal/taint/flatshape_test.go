package taint

import "testing"

// A copy of a slice of records keeps their fields apart (testdata/go/cases/flatshape).
func TestFlatShape(t *testing.T) { checkCase(t, "flatshape") }
