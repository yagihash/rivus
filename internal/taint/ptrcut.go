package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
)

// A write that a callee makes deep below a parameter (`rxs[0].st.last = m`: a list, an element, a field that holds an object, a field
// of that object) is cut at depth K. The location of a pointer that was loaded from a field is cut too, so the write lands on the
// cell that holds the pointer (`/[]/*/st`), and the `/*` step that mirror follows from there to the object is gone: what was written
// is a field of what the pointer in the cell points to. The caller knows where that pointer points (ptrAlias), so the write is to
// those objects as well.
//
// When the cut dropped field names, an object is written only if its class has a field of one of them (hasField, as in
// capCutMirror); an object on the way is followed whatever its class (`Wrap` holds the `Rx` that holds the `Stats`), for a few steps,
// through the cells that are its fields. A cut that dropped no name that could be told (an element, a captured variable: "") says
// nothing about where to write, and stays as it was.

// maxPtrCutHops bounds how many objects a write is followed through below the cut cell. It is not wider since the objects a
// write reaches, and with them the summaries, grow fast with it in code whose objects point to each other. The ptr_cut_limit
// record says where objects were left beyond it.
const maxPtrCutHops = 3

// ptrCutMirror adds the objects that the pointer in the cell c points to, and the ones those hold by pointer in their fields.
func (s *state) ptrCutMirror(c Loc, cutNames []string, add func(Loc)) {
	if len(s.ptrAlias) == 0 || s.eng.prog.HasEnv && ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart { // (not Rust)
		return
	}
	_, cutNames = splitCut(cutNames)
	cutNames = fieldNames(cutNames)
	for _, n := range cutNames {
		if n == "" {
			return
		}
	}
	frontier := sortedLocs(s.ptrAlias[c])
	seen := map[Loc]bool{}
	for hop := 0; hop < maxPtrCutHops && len(frontier) > 0; hop++ {
		var next []Loc
		for _, t := range frontier {
			if seen[t] {
				continue
			}
			seen[t] = true
			if s.hasField(t, cutNames) {
				add(t)
			}
			for slot, ts := range s.ptrAlias {
				if slot.Root == t.Root && pathDepth(slot.Path) == pathDepth(t.Path)+1 && pathHasPrefix(slot.Path, t.Path) {
					for u := range ts {
						next = append(next, u)
					}
				}
			}
		}
		// sorted: the order of the frontier is the order the cells are added in, and the map order must not decide it
		slices.SortFunc(next, cmpLoc)
		frontier = next
	}
	for _, t := range frontier {
		if !seen[t] && (s.hasField(t, cutNames) || s.holdsPointer(t)) {
			s.eng.notePtrCut(s.fn)
			return
		}
	}
}

// holdsPointer says whether a field of the object at t holds a pointer to another.
func (s *state) holdsPointer(t Loc) bool {
	for slot := range s.ptrAlias {
		if slot.Root == t.Root && pathDepth(slot.Path) == pathDepth(t.Path)+1 && pathHasPrefix(slot.Path, t.Path) {
			return true
		}
	}
	return false
}
