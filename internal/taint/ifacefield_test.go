package taint

import "testing"

// A model that writes to a writer held in a struct field, or through a pointer in a field of the type any, writes what it
// points to.
func TestWriteThroughAnInterfaceHeldInAField(t *testing.T) { checkCase(t, "ifacefield") }
