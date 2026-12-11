package taint

import "os"

// pathKeepOn is the experiment of keeping the path of the field of an argument in the result of a function that returns
// (a part of) its parameter: RIVUS_EXPERIMENT_PATHKEEP=0 turns it off (on by default on this branch, so that CI measures it). Measured only; not a feature.
var pathKeepOn = os.Getenv("RIVUS_EXPERIMENT_PATHKEEP") != "0"

// pathKeepDsts moves the destinations of an element of the result below the place where it was found under the argument.
func (s *state) pathKeepDsts(o *Output, oe OutElem, x expanded, dsts []Loc) []Loc {
	if !pathKeepOn || o.Kind != OutResult || oe.E.Kind != Param || oe.E.Mods() != "" ||
		x.From == nil || x.Enclosing || x.Rel == "" {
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
