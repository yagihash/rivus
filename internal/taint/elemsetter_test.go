package taint

import "testing"

// A setter appends a struct that holds an interface value, and the value is written through a method after the caller reads
// it back out of the slice (testdata/go/cases/elemsetter).
func TestElemSetterIface(t *testing.T) { checkCase(t, "elemsetter") }
