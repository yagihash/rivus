package taint

// place is what targetOf reads of a location that no element changes, with what it looked up of the cell there.
// A summary is applied to the same destinations for each of its elements, thousands of them, and nearly every time
// there is nothing to add: the places of a destination list are worked out once (dstList.targets).
//
// A place stays right while its state lives: the cut of a path and what is a number do not change, no cell is ever
// removed from a state, and the set and the count of a cell are filled in place. What is not there yet is looked up
// again.
type place struct {
	loc     Loc    // the location, its path cut at K
	norm    string // the path as it is looked at, before the cut
	trunc   bool   // the path was cut
	numeric bool   // a number or a bool
	set     Set    // what the cell holds; nil until there is a cell
	held    *int32 // the symbolic elements in the cell (state.paramElems); nil until there is one
}

func (s *state) placeOf(l Loc) place {
	// a place below a slice that may start later than its array is any element (elemidx.go), and a part that the declared
	// types do not have is not a place of its own (typedCell)
	var cut cutPath
	cut, l.Path = s.cutOf(l.Root, l.Path)
	return place{loc: Loc{l.Root, cut.path}, norm: l.Path, trunc: cut.trunc, numeric: s.numericLoc(l)}
}

func (s *state) placeAll(ls []Loc) []place {
	out := make([]place, len(ls))
	for i, l := range ls {
		out[i] = s.placeOf(l)
	}
	return out
}

// placeBelow is the place of the last location asked for below dst. A copy asks for one at each element that it reads,
// and the elements of one cell come one after another, with the same path below the source (collect).
//
// The place may be kept while the copy adds to the cells, and for any order of the elements (which only says how often
// it is found again). What placeOf reads is the location, the type of its root and what the state was made with
// (function, depth of the cut, options, declared types): an add changes none of it. The set and the count of the cell
// that targetAt fills in are the ones that an add fills in place, and what is not there yet is looked up again, so a
// cell that the copy itself makes, or fills past maxCellElems, is seen at the next element.
type placeBelow struct {
	dst   Loc
	asked bool
	rel   string
	loc   Loc
	p     place
}

// place is the location at rel below dst and its place.
func (b *placeBelow) place(s *state, rel string) (Loc, *place) {
	if !b.asked || b.rel != rel {
		b.asked, b.rel, b.loc = true, rel, Loc{b.dst.Root, b.dst.Path + rel}
		b.p = s.placeOf(b.loc)
	}
	return b.loc, &b.p
}
