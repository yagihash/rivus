package taint

import "testing"

// What the result of a function holds is followed to what the function was given, however the result was filled
// (testdata/go/cases/resultholds).
func TestResultHolds(t *testing.T) { checkCase(t, "resultholds") }
