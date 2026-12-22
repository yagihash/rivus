package taint

import "github.com/yagihash/rivus/internal/sg"

// The cell of a package variable shows what every function wrote to it (the global state) and what this function adds.
// The global state is copied into the cell only when the cell is read: a variable that very many functions write holds an
// element for each of them, and a copy of the whole of it in each analysis that writes one element makes the time grow
// with the square of the number of writers. Until then the cell holds what this function added, and add asks the global
// state whether an element is there already (storeHolds).
//
// The copy may be made late in the analysis because the global state does not change while one runs: what a function
// writes waits for the end of the level (commitGlobals).

// writeCells is the cell tree of a root to add to. It does not copy the global state.
func (s *state) writeCells(r Root) map[string]Set {
	m := s.cells[r]
	if m != nil {
		return m
	}
	m = map[string]Set{}
	s.cells[r] = m
	if r.V != nil && r.V.Kind == sg.KGlobal && len(s.eng.globals.cellsOf(r.V)) > 0 {
		if s.notCopied == nil {
			s.notCopied = map[Root]bool{}
		}
		s.notCopied[r] = true
		// the reads and writes of the other cells depend on it from here on, copied or not
		s.anyIdx = s.anyIdx || s.eng.globals.idx[r.V]
	}
	return m
}

// cellsOf is the cell tree of a root to read: all that is in it.
func (s *state) cellsOf(r Root) map[string]Set {
	m := s.writeCells(r)
	if !s.notCopied[r] {
		return m
	}
	delete(s.notCopied, r)
	for path, set := range s.eng.globals.cellsOf(r.V) {
		cp := m[path]
		if cp == nil {
			cp = make(Set, len(set))
			m[path] = cp
		}
		// none of them is in the cell: add leaves out what the global state holds
		for e := range set {
			cp[e] = nil
		}
	}
	return m
}

// touchedCells is cellsOf for a root that the function has read or written, and nil for any other.
func (s *state) touchedCells(r Root) map[string]Set {
	if s.cells[r] == nil {
		return nil
	}
	return s.cellsOf(r)
}

// storeHolds reports whether the element is in the cell by the global state alone, which is not copied into the cell.
func (s *state) storeHolds(l Loc, e Elem) bool {
	return s.notCopied[l.Root] && s.eng.globals.has(l.Root.V, l.Path, e)
}

// cellPaths is the number of paths of the cell tree cm of a root, with those of the global state that are not copied.
func (s *state) cellPaths(r Root, cm map[string]Set) int {
	if !s.notCopied[r] {
		return len(cm)
	}
	stored := s.eng.globals.cellsOf(r.V)
	n := len(stored)
	for path := range cm {
		if _, ok := stored[path]; !ok {
			n++
		}
	}
	return n
}
