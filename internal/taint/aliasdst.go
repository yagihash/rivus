package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// A write that a model row makes, a write of the body of a called function (its summary), or a write to an element of a
// map, goes to places that are made by adding steps to where its operand points (the content of a writer, a cell, a
// field). Where the operand points to a place only by the approximation of an alias (writeReach), every place made from it
// is reached that way too, and the hop that writes it has the pointer_alias note, as a write to a struct field has.

// aliasReach says how a place is reached only through an alias: what the note on a write to it is.
type aliasReach uint8

const (
	aliasNone    aliasReach = iota
	aliasTold               // made from such a place (the address of a field of it, what is read from it): the note only tells the reader
	aliasCounted            // the pointer that was written through was read by an alias: flatCauseOf reads the note
)

// aliasedDsts are the places that are reached only through an alias: a destination at or below one of them is too.
type aliasedDsts map[Loc]aliasReach

// add keeps the stronger of what is said of l.
func (a aliasedDsts) add(l Loc, r aliasReach) aliasedDsts {
	if a == nil {
		a = aliasedDsts{}
	}
	a[l] = max(a[l], r)
	return a
}

func (a aliasedDsts) reach(d Loc) aliasReach {
	out := aliasNone
	if hasCellSeg(d.Path) {
		// a place with "[]" covers a cell of it, so the places that cover d are not all prefixes of its path
		for l, r := range a {
			if r > out && l.Root == d.Root && pathCovers(l.Path, d.Path) {
				out = r
			}
		}
		return out
	}
	// only a prefix of d's path covers it: each is looked up, and the places are not walked
	for i := 0; i <= len(d.Path); i++ {
		if i == len(d.Path) || d.Path[i] == '/' {
			out = max(out, a[Loc{d.Root, d.Path[:i]}])
		}
	}
	return out
}

// hasCellSeg says whether a step of the path is a cell (isCellSeg).
func hasCellSeg(p string) bool {
	for i := 0; i < len(p); {
		seg, end := segAt(p, i)
		if isCellSeg(seg) {
			return true
		}
		i = end
	}
	return false
}

func (a aliasedDsts) covers(d Loc) bool { return a.reach(d) != aliasNone }

// among are the places of ls that are reached only through an alias, as storeAlias takes them.
func (a aliasedDsts) among(ls []Loc) aliasedDsts {
	var out aliasedDsts
	for _, l := range ls {
		if r := a.reach(l); r != aliasNone {
			out = out.add(l, r)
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
		a = a.add(l, aliasCounted)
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
		for l, r := range s.writeReach(p) {
			a = a.add(l, r)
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
	return s.reachHop(a.reach(d), w, pos)
}

// reachHop is the hop w of a write to a place that is reached as r says.
func (s *state) reachHop(r aliasReach, w *why, pos ir.Pos) *why {
	switch r {
	case aliasCounted:
		return s.withAliasNote(w, pos)
	case aliasTold:
		return s.withToldAliasNote(w, pos)
	}
	return w
}

// withToldAliasNote is withAliasNote for a write of the body of a called function, and for a write to a place that is made
// from one that an alias reaches. There the note only tells the reader of
// a path: flatCauseOf does not read it, so the summaries made from the hop, and with them the findings, are those without it.
func (s *state) withToldAliasNote(w *why, pos ir.Pos) *why {
	if slices.ContainsFunc(w.notes(), func(n *Uncertainty) bool { return n.Kind == KindPointerAlias }) {
		return w // the hop has one that counts already
	}
	c := s.withAliasNote(w, pos)
	c.mk().aliasTold = true
	return c
}
