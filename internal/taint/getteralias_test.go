package taint

import "testing"

// A pointer that a callee returns out of a field of its parameter is an alias in the caller (testdata/go/cases/getteralias).
func TestGetterAlias(t *testing.T) { checkCase(t, "getteralias") }
