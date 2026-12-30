package taint

import (
	"slices"
	"strings"
	"testing"
)

// A model that writes to a writer read through a pointer or from a captured variable is noted where the write is not
// followed to what is there, and only there.
func TestWriteThroughAWriterReadFromAVariableIsNoted(t *testing.T) {
	checkCase(t, "writervar")
	res, _ := runCase(t, "writervar")
	var noted []string
	for _, u := range res.Uncertainties {
		if u.Kind == KindUnsupported && u.Detail == writerVarDetail {
			noted = append(noted, strings.TrimPrefix(u.Func, "example.com/cases/cases/writervar."))
		}
	}
	slices.Sort(noted)
	want := []string{"clos$1", "invoke", "localVar$1", "ptr"}
	if !slices.Equal(noted, want) {
		t.Errorf("noted in %q, want %q", noted, want)
	}
}
