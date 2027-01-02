package taint

import "github.com/yagihash/rivus/internal/ir"

// appendEnclosing appends what a read gets from the element e of the cell c, a cell that holds the place that is read
// (rest is the read path below it). Both ways of reading a root (collectUncached, and collectIdx for a root with "[k]"
// cells) go through it: a "[k]" cell anywhere in a function changes which cells a read matches, never what a cell above
// the read gives.
func (s *state) appendEnclosing(out []found, c Loc, e Elem, rest string) []found {
	// a value that a closure captured is below its step (capcells.go): what is on the whole of the value that holds the
	// closure is not what it captured, only the element of a parameter is (a caller says what is there)
	if e.Kind != Param {
		if hasCapSeg(rest) {
			return out
		}
		x, ok := s.below(e, rest)
		if !ok {
			return out
		}
		return append(out, found{E: x, Cell: c, Orig: e})
	}
	// Without the bound a recursive structure would extend the path in every pass, forever.
	root := s.paramAt(int(e.Param))
	joined := e.Path() + extendBy(e, rest)
	tp, cut := s.trunc(root, joined, s.k())
	// a part of the parameter that its declared type does not have is not an element of its own
	tp, cut = s.typedCell(root, joined, tp, cut)
	if ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart {
		// the joined path has steps that are not the object's (see elemHeld)
		if alt, ok := elemHeld(e.Path(), rest); ok {
			tp2, cut2 := s.trunc(root, alt, s.k())
			out = append(out, found{E: e.WithPath(tp2), Cell: c, Orig: e, Cut: cut2})
		}
	}
	return append(out, found{E: e.WithPath(tp), Cell: c, Orig: e, Cut: cut})
}
