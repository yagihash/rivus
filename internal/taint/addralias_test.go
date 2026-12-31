package taint

import "testing"

// The address of a field that a callee puts into a field of another object is an alias in the caller (testdata/go/cases/addralias).
func TestFieldAddressAlias(t *testing.T) { checkCase(t, "addralias") }
