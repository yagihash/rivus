package taint

import "testing"

// A parameter that a callee returns in a result after the first, and one that it keeps in a struct inside a struct that it
// returns by pointer, are the same object in the caller (testdata/go/cases/retsecond).
func TestReturnedParamInLaterResult(t *testing.T) { checkCase(t, "retsecond") }
