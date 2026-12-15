package taint

import "testing"

// A constant that a call gives to the key parameter of a function is the key there (testdata/go/cases/constargs).
func TestConstArgsKeyCells(t *testing.T) { checkCase(t, "constargs") }
