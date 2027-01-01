package taint

import "testing"

// A method writes through an interface value that it reads out of an element of its receiver, and the caller sees the
// write (testdata/go/cases/elemwrite).
func TestElemWrite(t *testing.T) { checkCase(t, "elemwrite") }
