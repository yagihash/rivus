package taint

import (
	"slices"
	"strings"
	"testing"
)

// A method writes through an interface value that it reads out of an element of its receiver, and the caller sees the
// write (testdata/go/cases/elemwrite).
func TestElemWrite(t *testing.T) {
	res, _ := runCase(t, "elemwrite")
	noted := 0
	for _, f := range res.Findings {
		if !strings.Contains(f.Sink.Snippet, "@sink(variadic)") {
			continue
		}
		noted++
		if !slices.ContainsFunc(f.Uncertainties, func(u *Uncertainty) bool { return u.Kind == KindPointerAlias }) {
			t.Errorf("the write to an element that is not told apart has no %s: %v", KindPointerAlias, f.Uncertainties)
		}
	}
	if noted != 1 {
		t.Errorf("findings at the other element = %d, want 1", noted)
	}
	checkCase(t, "elemwrite")
}
