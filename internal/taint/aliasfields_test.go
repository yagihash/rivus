package taint

import "testing"

// One object that two fields of a result hold is one object in the caller (testdata/go/cases/sharedfields).
func TestSharedResultFields(t *testing.T) {
	checkCase(t, "sharedfields")
}
