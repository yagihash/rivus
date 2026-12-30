package taint

import "testing"

// A function that picks a field by a name takes only the arm of the constant a call gives it (testdata/go/cases/namedfield).
func TestNamedFieldArms(t *testing.T) { checkCase(t, "namedfield") }
