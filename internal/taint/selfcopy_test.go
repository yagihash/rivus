package taint

import "testing"

// A store that writes a copy of what a parameter points to back there does not overwrite what the caller held, and a store of another
// value does (testdata/go/cases/selfcopy).
func TestStoreOfACopyIsNoOverwrite(t *testing.T) { checkCase(t, "selfcopy") }
