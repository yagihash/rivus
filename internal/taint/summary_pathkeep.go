package taint

import (
	"os"
	"strings"
)

// pathKeepOn is the experiment of keeping the path of the field of an argument in the result of a function that returns
// (a part of) its parameter: RIVUS_EXPERIMENT_PATHKEEP=0 turns it off (on by default on this branch, so that CI measures it). Measured only; not a feature.
var pathKeepOn = os.Getenv("RIVUS_EXPERIMENT_PATHKEEP") != "0"

// pathKeepRel says whether the place where the element was found below the argument (Rel) may be kept in the result. It is
// not kept when
//   - Rel has a segment of an element ("[k]", "[]", "[~k]"): a function that changes the places of the elements (slices.Concat,
//     slices.Repeat) puts an element where the caller reads another index;
//   - Rel is below a captured value ("/cap:"): capDsts adds that Rel already, so it would be added twice;
//   - the element was found in several cells (expanded.Dup): expansion keeps the first cell only, and it may be the cell of
//     another field (a lump of the elements of a container), so the field that is read may be the one that was dropped.
func pathKeepRel(x expanded) bool {
	return !x.Dup && !strings.Contains(x.Rel, "[") && !hasCapSeg(x.Rel)
}

// pathKeepDsts moves the destinations of an element of the result below the place where it was found under the argument.
func (s *state) pathKeepDsts(o *Output, oe OutElem, x expanded, dsts []Loc) []Loc {
	if !pathKeepOn || o.Kind != OutResult || oe.E.Kind != Param || oe.E.Mods() != "" ||
		x.From == nil || x.Enclosing || x.Rel == "" || !pathKeepRel(x) {
		return dsts
	}
	out := make([]Loc, 0, len(dsts))
	for _, d := range dsts {
		p, cut := s.trunc(d.Path+x.Rel, s.k())
		if cut {
			out = append(out, d)
			continue
		}
		out = append(out, Loc{d.Root, p})
	}
	return out
}
