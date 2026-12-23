package taint

import "testing"

// A pointer that a callee puts into a cell of another object is an alias in the caller (testdata/go/cases/setteralias).
func TestSetterAlias(t *testing.T) { checkCase(t, "setteralias") }
