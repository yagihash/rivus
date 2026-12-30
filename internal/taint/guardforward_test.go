package taint

import "testing"

// An interface value passed on unchanged keeps the type the caller gave it (testdata/go/cases/forwardtype).
func TestPassedOnInterfaceKeepsItsType(t *testing.T) { checkCase(t, "forwardtype") }
