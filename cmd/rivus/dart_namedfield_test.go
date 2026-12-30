package main

import "testing"

// A method that picks a field by a name takes only the arm of the constant a call gives it (testdata/dart/cases/namedfield).
func TestDartNamedFieldArms(t *testing.T) {
	t.Parallel()
	runDartFieldBranch(t, "namedfield", 7)
}
