package taint

import "testing"

// The answers of typedWalk are kept for a function: one that is kept must be that of the same type and path, whatever the
// root, and a path that was asked for a root of another type must not give its answer.
func TestTypedWalkKeptAnswers(t *testing.T) {
	l := loadModule(t, typedPathModule)
	e := l.engine(l.sites(emptyRules()), emptyRules(), DefaultOptions())
	var s *state
	for _, fn := range e.prog.Funcs {
		if fn.ID == "zz.F" {
			s = e.newState(fn)
		}
	}
	n, str := Root{V: s.fn.Params[0], Idx: -1}, Root{V: s.fn.Params[8], Idx: -1}
	for _, c := range []struct {
		root Root
		path string
		at   int
		end  typedEnd
	}{
		{n, "/A", 2, typedHeld},
		{str, "/A", 0, typedNothing},
		{n, "/Missing", 0, typedMissing},
		{n, "/A/x", 2, typedNothing},
	} {
		for range 2 {
			if at, end := s.typedWalk(Loc{c.root, c.path}); at != c.at || end != c.end {
				t.Errorf("typedWalk(%s %q) = %d, %d; want %d, %d", c.root.V.Type, c.path, at, end, c.at, c.end)
			}
		}
	}
}
