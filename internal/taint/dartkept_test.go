package taint

import "testing"

// A function that keeps the object it makes on its own side and returns it: each function of
// testdata/dart/cases/kept whose name ends in F has a finding, and those that end in C have none.
func TestDartCaseKeptResult(t *testing.T) {
	testDartCaseFC(t, "kept", 11)
}
