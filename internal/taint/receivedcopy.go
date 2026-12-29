package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

// A copy of a received value (emptyreceived.go) is the received value: what is moved of it keeps its type, so that a
// sink of a field that it usually does not carry gives the note there too (r.Clone(ctx), r.WithContext(ctx)). What was
// written into a field before the copy, or is written after it, is not of the value itself and is reached as ever.

// receivedMove is moveShapeOf where the result is of a type with a field that a received value usually does not carry,
// and otherMove everywhere else.
func (s *state) receivedMove(cc *callCtx, fl model.Flow, from, to model.Selector, sanitized bool) moveShape {
	if len(s.eng.receivedEmpty) == 0 || ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangGo {
		return otherMove
	}
	shape := s.moveShapeOf(cc, fl, from, to, sanitized)
	if shape == otherMove || !s.eng.receivedEmpty[s.typeKey(typeOf(cc.roots[to.Index].V))] {
		return otherMove
	}
	return shape
}

// viewSkip is what the copy of sl leaves out. Besides the places of a copied value, keep_shape reads views below them
// (elemViews), which find what the value itself holds as if it were read out of it: that is left to the read of the
// place itself.
func viewSkip(sl Loc, copied []Loc, skip func(f found) bool) func(f found) bool {
	if len(copied) == 0 || slices.Contains(copied, sl) {
		return skip
	}
	return func(f found) bool {
		return slices.ContainsFunc(copied, func(l Loc) bool { return f.Cell.Root == l.Root && pathHasPrefix(l.Path, f.Cell.Path) }) ||
			(skip != nil && skip(f))
	}
}

// movedElem is the element that a move makes of what it found. What a copy takes of the value itself (not of a place
// below it) is still the value; every other move makes something else of it.
func (s *state) movedElem(f found, shape moveShape) Elem {
	if shape == copyMove && f.Rel == "" {
		return s.carried(f)
	}
	return s.carried(f).WithWhole()
}

// beyondCopied is what the context beside a copy (src) carries that the copied value does not have itself. The context of
// a request (r.Context()) has all that the request has, and no field of the copy is filled from its context.
func (s *state) beyondCopied(cc *callCtx, to model.Selector, src []found) []found {
	v := s.copiedValue(cc, to)
	if v == nil {
		return src
	}
	// an element as whoever reads the value sees it, without what says how it was read
	bare := func(e Elem) Elem { return operandElem(e.anyType()) }
	own := map[Elem]bool{}
	for _, f := range s.flatten(s.locs(v)) {
		if f.Rel == "" {
			own[bare(f.E)] = true
		}
	}
	return slices.DeleteFunc(slices.Clone(src), func(f found) bool { return own[bare(f.E)] })
}
