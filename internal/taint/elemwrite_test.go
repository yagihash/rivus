package taint

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// A method writes through an interface value that it reads out of an element of its receiver, and the caller sees the
// write (testdata/go/cases/elemwrite).
func TestElemWrite(t *testing.T) {
	res, _ := runCase(t, "elemwrite")
	// the note that a finding at a sink of each tag must have, and how many findings there are
	for _, c := range []struct {
		tag, kind string
		n         int
	}{
		{"@sink(variadic)", KindPointerAlias, 1}, // the write to an element that is not told apart
		{"@sink(deep)", KindAccessPathTruncated, 2},
	} {
		noted := 0
		for _, f := range res.Findings {
			if !strings.Contains(f.Sink.Snippet, c.tag) {
				continue
			}
			noted++
			if !slices.ContainsFunc(f.Uncertainties, func(u *Uncertainty) bool { return u.Kind == c.kind }) {
				t.Errorf("the finding at %s has no %s: %v", f.Sink.Snippet, c.kind, slices.Sorted(maps.Keys(kindsOf(f.Uncertainties))))
			}
		}
		if noted != c.n {
			t.Errorf("findings at %s = %d, want %d", c.tag, noted, c.n)
		}
	}
	checkCase(t, "elemwrite")
}
