package taint

import "testing"

// A struct put into an interface by value shares what its pointers point to with the original (testdata/go/cases/boxed).
func TestStructInInterface(t *testing.T) { checkCase(t, "boxed") }
