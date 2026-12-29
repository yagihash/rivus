package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// A write that a model row makes, a write of the body of a called function (its summary), or a write to an element of a
// map, goes to places that are made by adding steps to where its operand points (the content of a writer, a cell, a
// field). Where the operand points to a place only by the approximation of an alias (writeAlias), every place made from it
// is reached that way too, and the hop that writes it has the pointer_alias note, as a write to a struct field has.

// aliasedDsts are the places that are reached only through an alias: a destination at or below one of them is too.
type aliasedDsts map[Loc]bool

func (a aliasedDsts) covers(d Loc) bool {
	for l := range a {
		if l.Root == d.Root && pathCovers(l.Path, d.Path) {
			return true
		}
	}
	return false
}

// among are the places of ls that are reached only through an alias, as storeAlias takes them.
func (a aliasedDsts) among(ls []Loc) map[Loc]bool {
	var out map[Loc]bool
	for _, l := range ls {
		if a.covers(l) {
			if out == nil {
				out = map[Loc]bool{}
			}
			out[l] = true
		}
	}
	return out
}

// notesAliasWrites says whether a write can be reached only by an alias here. Go only: the other languages keep their
// notes as they are.
func (s *state) notesAliasWrites() bool {
	return (len(s.ptrAlias) > 0 || len(s.copyOf) > 0 || len(s.aliasCalls) > 0) && ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangGo
}

// addAliasPlaces adds the places that the functions that make the destinations say are reached only by an alias.
func (s *state) addAliasPlaces(a aliasedDsts, ls []Loc) aliasedDsts {
	if !s.notesAliasWrites() {
		return a
	}
	for _, l := range ls {
		if a == nil {
			a = aliasedDsts{}
		}
		a[l] = true
	}
	return a
}

// addWriteAlias adds what writing through the pointer v, and through the pointers inside it when it is an interface value,
// reaches only by an alias.
func (s *state) addWriteAlias(a aliasedDsts, v *sg.Value) aliasedDsts {
	if !s.notesAliasWrites() || v == nil {
		return a
	}
	for _, p := range append(ifacePointers(v), v) {
		for l := range s.writeAlias(p) {
			if a == nil {
				a = aliasedDsts{}
			}
			a[l] = true
		}
	}
	return a
}

// modelWriteAlias is what a flow of a model to the position `to` reaches only by an alias: through the operands that
// the position names, and through the elements of a variadic slice made here (row.Columns(&a, c.p)).
func (s *state) modelWriteAlias(cc *callCtx, to model.Selector) aliasedDsts {
	var vals []*sg.Value
	switch to.Kind {
	case model.SelResult:
		return nil
	case model.SelVararg:
		elems, ok := s.varargElements(cc, to)
		if !ok {
			elems = cc.args[len(cc.args)-1:]
		}
		vals = elems
	default:
		vals = s.selectVals(cc, to)
	}
	var a aliasedDsts
	for _, v := range vals {
		a = s.addWriteAlias(a, v)
		for _, e := range s.variadicElems(v) {
			a = s.addWriteAlias(a, e)
		}
	}
	return a
}

// aliasHop is the hop w of a write to d, with the pointer_alias note when d is reached only by an alias.
func (s *state) aliasHop(a aliasedDsts, d Loc, w *why, pos ir.Pos) *why {
	if a.covers(d) {
		return s.withAliasNote(w, pos)
	}
	return w
}

// withToldAliasNote is withAliasNote for a write of the body of a called function. There the note only tells the reader of
// a path: flatCauseOf does not read it, so the summaries made from the hop, and with them the findings, are those without it.
func (s *state) withToldAliasNote(w *why, pos ir.Pos) *why {
	if slices.ContainsFunc(w.notes(), func(n *Uncertainty) bool { return n.Kind == KindPointerAlias }) {
		return w // the hop has one that counts already
	}
	c := s.withAliasNote(w, pos)
	c.mk().aliasTold = true
	return c
}
