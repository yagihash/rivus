package taint

import "github.com/yagihash/rivus/internal/sg"

// expandOnce is expandKeep without the entries that can add nothing after an earlier one. The result of a call that hands
// back its argument points to the argument's objects besides its own (retAliasLocs), so after k such calls the same element
// is found at the same place in each of k objects. Each copy was then compared with every destination, which are those k
// objects too: the work grew with the cube of the fields that hold a value, for every call.
//
// The caller may use it only while no hop has guards (s.guarded is false, and neither the call nor the output has any):
// the copies then differ only in the cell they were read from, which decides nothing but the reason (a cell keeps the
// first one), and in what dropRepeated merges (alsoFound). A symbolic element of a part of a parameter is kept in all its copies, because a cell that has grown
// past maxCellElems in the meantime takes the next copy as the whole parameter (targetOf).
func (s *state) expandOnce(e Elem, argv []*sg.Value) []expanded {
	if r, ok := s.onceMemo[e]; ok {
		return r
	}
	r := dropRepeated(s.expandKeep(e, argv))
	if s.onceMemo != nil {
		s.onceMemo[e] = r
	}
	return r
}

// repeatKey is everything of an expanded entry that says what is added, and where to.
type repeatKey struct {
	e         Elem
	rel       string
	enclosing bool
	read      bool // it was read from a cell
	isElement bool // the cell it was read from is an element of a container (foundIsElement)
}

// dropRepeated keeps the first of the entries that have the same repeatKey, in their order. xs is not changed.
func dropRepeated(xs []expanded) []expanded {
	if len(xs) < 2 {
		return xs
	}
	seen := make(map[repeatKey]int, len(xs)) // the place in out of the one that is kept
	out := make([]expanded, 0, len(xs))
	for _, x := range xs {
		if !x.Unguarded && (x.E.Kind != Param || x.E.Path() == "") {
			k := repeatKey{e: x.E, rel: x.Rel, enclosing: x.Enclosing}
			if x.From != nil {
				k.read, k.isElement = true, foundIsElement(*x.From)
			}
			if at, ok := seen[k]; ok {
				out[at].alsoFound(x.mark, x.IfPanics)
				continue
			}
			seen[k] = len(out)
		}
		out = append(out, x)
	}
	return out
}
