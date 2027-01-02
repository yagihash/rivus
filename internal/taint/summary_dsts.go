package taint

import "github.com/yagihash/rivus/internal/ir"

// dstList is the destinations of one output of a summary at one call, with what is worked out from them once for all
// of its elements: an output may have hundreds of destinations and thousands of elements.
type dstList struct {
	locs     []Loc
	distinct []place             // targets; nil until asked for
	written  []Loc               // writes; nil until asked for
	below    map[string]*dstList // under
	// the destinations that only ptrCutMirror adds (dstSet.ptrCut): some elements are not written there
	ptrCut map[Loc]bool
	// the destinations reached through an element that a call returned (which element it is, is not told), as they are
	// before rel; nil where there is none
	elems map[Loc]bool
	rel   string // what under put after each destination
	id    int    // nothingMemo.id plus one; 0 until asked for
}

// element says whether l, one of locs, is reached through an element that a call returned.
func (d *dstList) element(l Loc) bool {
	return d.elems[Loc{l.Root, l.Path[:len(l.Path)-len(d.rel)]}]
}

// under is the list of the places at rel below the destinations.
func (d *dstList) under(rel string) *dstList {
	u := d.below[rel]
	if u == nil {
		if d.below == nil {
			d.below = map[string]*dstList{}
		}
		u = &dstList{locs: capDsts(d.locs, rel), elems: d.elems, rel: d.rel + rel, ptrCut: d.ptrCut}
		d.below[rel] = u
	}
	return u
}

// targets is the destinations without those that add treats as one before them. The first of each stays, in the order
// of the list. Many paths that differ below K are one cell, so addsNothing, which asks the same of each, is given these.
func (d *dstList) targets(s *state) []place {
	if d.distinct == nil {
		d.distinct = s.placeAll(d.firstOfEach(s, 1))
		s.dstsPlaced += len(d.distinct)
	}
	return d.distinct
}

// writes is the destinations that an element has to be added to: what is left out would find the cell as the ones before
// it left it. Two of each stay, as the first addition can fill the cell past maxCellElems, and then the second adds the
// whole of the parameter as well (targetOf). All stay where each addition counts by itself: a number that taint stops at
// (countNumericStop), and in Dart the name that the cut dropped (noteCut).
func (d *dstList) writes(s *state) []Loc {
	if s.fn != nil && ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart {
		return d.locs
	}
	if d.written == nil {
		d.written = d.firstOfEach(s, 2)
	}
	return d.written
}

// firstOfEach keeps the first n of the destinations that add does not tell apart: the same root, the same path once it
// is cut at K, cut or not alike (targetOf decides by nothing else of a location), and written by the same elements
// (ptrCut).
func (d *dstList) firstOfEach(s *state, n int) []Loc {
	if len(d.locs) <= n {
		return d.locs
	}
	type cell struct {
		loc           Loc
		trunc, ptrCut bool
	}
	seen := make(map[cell]int, len(d.locs))
	var out []Loc
	for _, l := range d.locs {
		cut, norm := s.cutOf(l.Root, l.Path)
		c := cell{Loc{l.Root, cut.path}, cut.trunc, d.ptrCut[l]}
		if seen[c] < n || s.numericLoc(Loc{l.Root, norm}) {
			seen[c]++
			out = append(out, l)
		}
	}
	return out
}
