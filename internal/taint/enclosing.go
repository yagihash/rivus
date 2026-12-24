package taint

import "github.com/yagihash/rivus/internal/ir"

// appendEnclosing appends what a read gets from the element e of the cell c, a cell that holds the place that is read
// (rest is the read path below it). Both ways of reading a root (collectUncached, and collectIdx for a root with "[k]"
// cells) go through it: a "[k]" cell anywhere in a function changes which cells a read matches, never what a cell above
// the read gives.
func (s *state) appendEnclosing(out []found, c Loc, e Elem, rest string, capCut bool) []found {
	// a value that a closure captured is below its step (capcells.go): what is on the whole of the value that holds the
	// closure is not what it captured, only the element of a parameter is (a caller says what is there). But where a cut
	// put a capture on the whole (capCut: the cell holds capCutElem), it is what a closure captured
	if e.Kind != Param {
		if hasCapSeg(rest) {
			if capCut && e != capCutElem {
				out = append(out, found{E: e, Cell: c, Orig: e, Cut: true})
			}
			return out
		}
		return append(out, found{E: e, Cell: c, Orig: e})
	}
	// Without the bound a recursive structure would extend the path in every pass, forever.
	tp, cut := s.trunc(e.Path()+extendBy(e, rest), s.k())
	if ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart {
		// the joined path has steps that are not the object's (see elemHeld)
		if alt, ok := elemHeld(e.Path(), rest); ok {
			tp2, cut2 := s.trunc(alt, s.k())
			out = append(out, found{E: e.WithPath(tp2), Cell: c, Orig: e, Cut: cut2})
		}
	}
	return append(out, found{E: e.WithPath(tp), Cell: c, Orig: e, Cut: cut})
}
