package taint

import "testing"

// flatCauseOf lets the note of a dynamic call through (onlyContainerNotes), so a wrapper of a call through an interface keeps
// the fields of the record apart, with candidates that copy it and with one that carries it through a function with no model
// (testdata/go/cases/dynkeepshape).
func TestDynamicCallNoteKeepsShape(t *testing.T) { checkCase(t, "dynkeepshape") }
