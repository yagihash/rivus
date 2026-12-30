package taint

import "testing"

// A pointer asserted out of a converted interface value is the pointer that was put in (testdata/go/cases/assertsame).
func TestAssertedSame(t *testing.T) { checkCase(t, "assertsame") }
