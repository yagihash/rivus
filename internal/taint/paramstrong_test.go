package taint

import "testing"

// A read of a place that a store through a parameter's pointee overwrote in the same block does not see what the caller held there
// (testdata/go/cases/paramstrong).
func TestParamStrongStore(t *testing.T) { checkCase(t, "paramstrong") }
