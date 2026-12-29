package taint

import "testing"

// A decode into the address of a variable also writes what the variable holds (testdata/go/cases/intoheld).
func TestDecodeIntoWhatAVariableHolds(t *testing.T) { checkCase(t, "intoheld") }
