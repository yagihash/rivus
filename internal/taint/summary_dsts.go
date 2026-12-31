package taint

// dstList is the destinations of one output of a summary at one call, with what is worked out from them once for all
// of its elements: an output may have hundreds of destinations and thousands of elements.
type dstList struct {
	locs     []Loc
	distinct []Loc               // targets; nil until asked for
	below    map[string]*dstList // under
	// the destinations reached through an element that a call returned (which element it is, is not told), as they are
	// before rel; nil where there is none
	elems map[Loc]bool
	rel   string // what under put after each destination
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
		u = &dstList{locs: capDsts(d.locs, rel), elems: d.elems, rel: d.rel + rel}
		d.below[rel] = u
	}
	return u
}

// targets is the destinations without those that add treats as one before them: the same root, the same path once it
// is cut at K, and cut or not alike (targetOf decides by nothing else of a location). The first of each stays, in the
// order of the list. Many paths that differ below K are one cell, so addsNothing, which asks the same of each, is
// given these; what adds the element goes over all of locs.
func (d *dstList) targets(s *state) []Loc {
	if d.distinct != nil {
		return d.distinct
	}
	if len(d.locs) < 2 {
		return d.locs
	}
	type cell struct {
		loc   Loc
		trunc bool
	}
	seen := make(map[cell]bool, len(d.locs))
	for _, l := range d.locs {
		cut, _ := s.cutOf(l.Path)
		c := cell{Loc{l.Root, cut.path}, cut.trunc}
		if !seen[c] {
			seen[c] = true
			d.distinct = append(d.distinct, l)
		}
	}
	return d.distinct
}
