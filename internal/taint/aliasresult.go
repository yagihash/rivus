package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// What the results of a Go function hold, for its summary.
//
// ptrAlias says which cells hold a pointer to what, however the function came to it: its own stores, what the summaries of the
// functions that it calls say, copies. The OutResult entries are read from it at the object that each result is, so a new way
// for a pointer to get into a cell needs no rule here.
//
// What is said, and what is not:
//   - a cell, of the result or of an object that it holds, that points to a parameter or to a part of one (heldParams);
//   - not an element of a container (elementOfParam): the alias would be one for every element;
//   - not the result itself being a parameter or a part of one: paramResultAliases and fieldGetterAliases say that;
//   - not through a result that is a pointer or an interface of a method (`e.newState(fn)`, `db.Begin()`): the object it makes
//     often points back to what everything else hangs from, and a write through such a pointer is applied to it in every
//     caller, which makes the work of a recursive program much larger. The write through it is missed, and noted
//     (unfollowed.go). A struct handed back by value is said by methods too.
//
// What a parameter's own cells hold is not read here: a setter says only its own stores (paramStoreAliases).

// resultAliases are the OutResult entries of the function (said), and for a method those that it knows and does not say
// (unsaid, Summary.Unfollowed).
func (s *state) resultAliases(g *heldGraph) (said, unsaid []AliasOut) {
	said, pointed := s.valueResultAliases(g), s.madeResultAliases(g)
	if s.fn.Recv {
		return said, pointed
	}
	return append(said, pointed...), nil
}

// madeResultAliases are the entries of the objects that are handed back by pointer or in an interface (madeResults). Their
// order does not matter either: boundAliases and distinctAliases sort them.
func (s *state) madeResultAliases(g *heldGraph) []AliasOut {
	var out []AliasOut
	for root, indexes := range s.madeResults() {
		for _, a := range s.heldParams(g, Loc{root, ""}, "", root) {
			for _, i := range indexes {
				a.Kind, a.Index = OutResult, i
				out = append(out, a)
			}
		}
	}
	return out
}

// valueResultAliases are the entries of the structs and the arrays that are handed back by value: of the cells of the value,
// and of those that it is a copy of (copyOf), each with the path of the result that it is. The order of the entries does not
// matter: boundAliases sorts them.
func (s *state) valueResultAliases(g *heldGraph) []AliasOut {
	// the copies, by the root of what they are copied into
	copies := map[Root][]Loc{}
	for dst := range s.copyOf {
		copies[dst.Root] = append(copies[dst.Root], dst)
	}
	var out []AliasOut
	s.resultLocs(func(i int, r *sg.Value, l Loc) {
		if r.Class != ir.ClassStruct || !s.mayHoldPointer(r) {
			return
		}
		type part struct {
			cell Loc
			path string
		}
		seen := map[part]bool{{l, ""}: true}
		work := []part{{l, ""}}
		for len(work) > 0 {
			c := work[len(work)-1]
			work = work[:len(work)-1]
			for _, a := range s.heldParams(g, c.cell, c.path, c.cell.Root) {
				a.Kind, a.Index = OutResult, i
				out = append(out, a)
			}
			for _, dst := range copies[c.cell.Root] {
				if !pathHasPrefix(dst.Path, c.cell.Path) {
					continue
				}
				path, _ := s.trunc(c.path+dst.Path[len(c.cell.Path):], s.k())
				for _, src := range s.copyOf[dst] {
					if next := (part{src, path}); !seen[next] {
						seen[next] = true
						work = append(work, next)
					}
				}
			}
		}
	})
	return out
}
