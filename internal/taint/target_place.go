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
