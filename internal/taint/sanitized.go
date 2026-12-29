package taint

import (
	"maps"
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// sanitizesBody says whether the sanitizer rows of the symbol say that what the body of the function gives out is clean: what it
// returns is dropped (callCtx.noResult), and so is what a direct call writes where the rows write (callCtx.clean).
func (s *state) sanitizesBody(sym string) bool {
	return len(s.eng.rules.Sanitizers[sym]) > 0 && !s.eng.rules.ReadsImpls(sym)
}

// besideRows is the call cc, which rows describe, as the body that is read beside them sees it: under a sanitizer row
// without what the body gives out.
func (s *state) besideRows(cc *callCtx) *callCtx {
	if !s.sanitizesBody(cc.sym) {
		return cc
	}
	x := *cc
	x.noResult = true
	if k := cc.in.Callee.Kind; k != ir.CalleeDynamic && !staticImplOfModelledTrait(cc.in) {
		x.clean, x.checkedElems = s.sanitizedPlaces(cc)
	}
	return &x
}

// sanitizedPlaces are the places of the operands that the sanitizer rows of the call write (the `to` of their flows): the row says
// that what arrives there is clean, so what the body writes there is not followed. A row without flows writes only the result.
// whole are places that are clean wherever the body writes them from. elems is for the rows that name single variadic arguments
// (`vararg0`): the body writes them through the slice, which does not tell them apart, so they are told at each destination.
func (s *state) sanitizedPlaces(cc *callCtx) (whole []Loc, elems checkedElems) {
	named := map[int]bool{}
	allElems := false
	for _, san := range s.eng.rules.Sanitizers[cc.sym] {
		for _, fl := range san.Flows {
			to, err := model.ParseDest(fl.To)
			if err != nil {
				continue
			}
			if to.Kind == model.SelVararg {
				if !to.All && !san.EveryVararg {
					named[to.Index] = true
					continue
				}
				// every element, so the slice that the body writes through as well
				allElems = true
				all, _ := s.varargDests(cc, model.Selector{Kind: model.SelVararg, All: true})
				whole = append(whole, all...)
				if len(cc.args) > 0 {
					whole = append(whole, s.writeLocs(cc.args[len(cc.args)-1])...)
				}
				continue
			}
			// a writer's content is a name of the model: the body writes it into the fields of the writer, so the whole writer is meant
			to.Content = false
			// which object a variable holds at the call is not told (argDests), so none of them is clean for being held
			fl.IntoHeld = false
			for _, v := range s.selectVals(cc, to) {
				// with a field that cannot be placed the flow writes the value whole, which says nothing of what the body writes there
				if dsts, _, note := s.argDests(cc.ofMove(fl), fl, to, v); note == nil {
					whole = append(whole, dsts...)
				}
			}
		}
	}
	if len(named) > 0 && !allElems {
		elems = s.checkedElemsOf(cc, named)
	}
	return whole, elems
}

// checkedElems are the places of the variadic arguments of a call: those that a row names, and those of the others.
type checkedElems struct {
	named, others []Loc
}

// checkedElemsOf is empty where the elements cannot be told apart (the slice is not made here): nothing is taken for clean.
func (s *state) checkedElemsOf(cc *callCtx, named map[int]bool) (c checkedElems) {
	if len(cc.args) == 0 {
		return c
	}
	slots, ok := s.varargSlots(cc.args[len(cc.args)-1])
	if !ok {
		return c
	}
	for _, k := range slices.Sorted(maps.Keys(slots)) {
		dsts, _ := s.varargDests(cc, model.Selector{Kind: model.SelVararg, Index: k})
		if named[k] {
			c.named = append(c.named, dsts...)
		} else {
			c.others = append(c.others, dsts...)
		}
	}
	return c
}

// covers says whether d is a place of a named element and of no other: a write of the body to any element may reach it, so a
// place that another element may also be is not clean (the same pointer given twice, two elements of one array).
func (c checkedElems) covers(d Loc) bool {
	for _, l := range c.others {
		if l.Root == d.Root && (pathCovers(l.Path, d.Path) || pathCovers(d.Path, l.Path)) {
			return false
		}
	}
	for _, l := range c.named {
		if l.Root == d.Root && pathCovers(l.Path, d.Path) {
			return true
		}
	}
	return false
}

// uncheckedDsts are the destinations of a write of the body through the variadic parameter (the last operand) that the rows
// which name single elements do not cover.
func (cc *callCtx) uncheckedDsts(param int, dsts []Loc) []Loc {
	if len(cc.checkedElems.named) == 0 || param != len(cc.argv())-1 {
		return dsts
	}
	var out []Loc
	for _, d := range dsts {
		if !cc.checkedElems.covers(d) {
			out = append(out, d)
		}
	}
	return out
}

// listOf is the destinations dsts of the output o as applySummary writes them: without what a row of the call checked.
func (cc *callCtx) listOf(o *Output, dsts []Loc) *dstList {
	if o.Kind == OutParam {
		dsts = cc.uncheckedDsts(o.Index, dsts)
	}
	return &dstList{locs: dsts}
}

// writesSanitized says whether a write of the body to path below the argument v is wholly at or below places that are clean.
func (s *state) writesSanitized(cc *callCtx, v *sg.Value, path string) bool {
	if len(cc.clean) == 0 {
		return false
	}
	dsts := s.ifaceTargets(v, path)
	for _, l := range s.writeLocs(v) {
		dsts = append(dsts, Loc{l.Root, l.Path + path})
	}
	for _, d := range dsts {
		if !slices.ContainsFunc(cc.clean, func(c Loc) bool { return c.Root == d.Root && pathCovers(c.Path, d.Path) }) {
			return false
		}
	}
	return len(dsts) > 0
}

// pathCovers says whether p is at or below place, where "[]" in place (the row names the elements) is also any one element or key.
// One way only: a place of one key does not cover a write to any key.
func pathCovers(place, p string) bool {
	for i, j := 0, 0; i < len(place); {
		if j >= len(p) {
			return false
		}
		a, n := segAt(place, i)
		b, m := segAt(p, j)
		if a != b && (a != "[]" || !isCellSeg(b)) {
			return false
		}
		i, j = n, m
	}
	return true
}

// argDests are the places of the argument v that a flow to the position `to` writes. The note is that of a field that is
// not placed (fieldDests). alias are places at or below which the destinations are there only because of ptrAlias,
// besides what writeAlias says of v (modelWriteAlias).
func (s *state) argDests(cc *callCtx, fl model.Flow, to model.Selector, v *sg.Value) (dsts, alias []Loc, note *Uncertainty) {
	here := append(append([]Loc(nil), s.writeLocs(v)...), s.pointeeOfInterface(v)...)
	if fl.Channel {
		here = s.writeThroughHandle(here)
	}
	if to.Content && s.contentOnly(to, v, s.eng.rules.SelfFirst[cc.sym]) {
		// what was written goes below the writer, in a step of its own: a field of the
		// writer (a file name, a setting) is not what was written to it, and a read of the
		// whole writer (`from: recv`) still sees it
		for i := range here {
			here[i].Path = pathJoin(here[i].Path, model.ContentStep)
		}
	}
	if toCell := s.modelCell(cc, to, v); toCell != "" {
		if pointsToContainerVar(s, v) {
			// a pointer to a variable that holds the container (a Rust `&mut`, a Go `&m` of a slice or a map): the value of the
			// variable is what the pointer points to ("/*"), and a move, an assignment or a read of the variable (load, store)
			// reads only that, so a cell written beside it would be left behind
			here = append(suffix(here, toCell), suffix(suffix(here, "*"), toCell)...)
		} else {
			here = suffix(here, toCell)
		}
	}
	if to.Part != "" {
		here = suffix(here, model.PartStep(to.Part)) // a named part of the position (`recv.value`)
	}
	// a pointer that was loaded out of a container, as it is written (no cell and no part of the model)
	if to.Cell == "" && to.Part == "" {
		direct, a := s.loadedPointees(v)
		here, alias = append(append(here, direct...), a...), a
	}
	if fl.IntoHeld {
		// the objects that the pointers stored at these places point to. Which one a variable holds at the call is not told:
		// every one that was ever stored in it is written
		held := s.elemPointees(here)
		for _, l := range held {
			if !slices.Contains(here, l) {
				alias = append(alias, l)
			}
		}
		here = append(here, held...)
	}
	// a variadic destination: the pointers that were stored in the slice the call was given
	// (row.Columns(&a, &b)) are where the data goes, as for a source that fills its arguments
	if to.Field != "" {
		dsts, a, note := s.argFieldDests(cc, to, v, here)
		return dsts, append(alias, a...), note
	}
	rest, a := s.sliceElemDests(v)
	return append(here, rest...), append(alias, a...), nil
}
