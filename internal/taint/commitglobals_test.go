package taint

import (
	"maps"
	"testing"

	"github.com/yagihash/rivus/internal/sg"
)

// The functions that read a package variable are analysed again when it grows, and only
// then: for every variable that grew, whichever of its new elements comes first.
func TestCommitGlobalsMarksReadersOfGrownVariables(t *testing.T) {
	a, b, c := &sg.Value{Name: "a"}, &sg.Value{Name: "b"}, &sg.Value{Name: "c"}
	ra1, ra2, rb, rc := &sg.Func{ID: "ra1"}, &sg.Func{ID: "ra2"}, &sg.Func{ID: "rb"}, &sg.Func{ID: "rc"}
	e := &Engine{globals: newGlobalStore(), dirty: map[*sg.Func]bool{}}
	// c holds the element already.
	e.globals.merge(c, "", Elem{})

	commit := func() map[*sg.Func]bool {
		clear(e.dirty)
		e.pendingReaders = []globalReader{{a, ra1}, {a, ra2}, {b, rb}, {c, rc}}
		e.pendingGlobals = []globalWrite{
			{g: a, path: "x", fn: "w"},
			{g: a, path: "y", fn: "w"},
			{g: b, path: "x", fn: "w"},
			{g: c, path: "", fn: "w"},
		}
		e.commitGlobals()
		return maps.Clone(e.dirty)
	}

	want := map[*sg.Func]bool{ra1: true, ra2: true, rb: true}
	if got := commit(); !maps.Equal(got, want) {
		t.Errorf("first commit: marked %v, want the readers of a and b", ids(got))
	}
	if got := commit(); len(got) != 0 {
		t.Errorf("the same writes again: marked %v, want none", ids(got))
	}
}

func ids(m map[*sg.Func]bool) []string {
	var out []string
	for fn := range m {
		out = append(out, fn.ID)
	}
	return out
}
