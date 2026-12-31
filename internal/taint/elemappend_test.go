package taint

import "testing"

// A struct that holds an interface value is appended to a slice, and the value is written through a method after it is read
// back out of the slice (testdata/go/cases/elemappend).
func TestElemAppendIface(t *testing.T) { checkCase(t, "elemappend") }
