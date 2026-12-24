package taint

import (
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A struct or an array held by value (Go).
//
// A copy of such a value takes the pointers inside it with it: what is written through a pointer in the copy (`g := h;
// g.first.v = x`, `h := twoP{a, b}` as a variable, a struct passed to a function) is written to the object that the original
// points to. The load of the value registers its own cell as a copy of the cell it was loaded from (loadCopies, copyOf); what
// follows gives a store of the value and a load of a pointer out of the copy what the original holds.

// heldCopyPointees are the places that the pointer in slot points to beyond what ptrAlias says of the slot itself:
//   - what is said of any element, when the slot is in an element of a constant index or key (`[]S{{p}}` is stored as "[]"
//     and read as "[0]"),
//   - what the cells that the slot's cell is a copy of hold (a map's value, the result of a load that no variable keeps),
//   - for a copy of a cell that the function did not make (a parameter, a package variable), which object the pointer points to
//     is not known here, and it is named by the original's own path ("<original>/<field>/*"), so that the summary says that the
//     caller's object is written.
func (s *state) heldCopyPointees(slot Loc) []Loc {
	if s.eng.prog.HasEnv || ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangGo {
		return nil
	}
	var out []Loc
	seen := map[Loc]bool{slot: true}
	work := []Loc{slot}
	add := func(l Loc) {
		l.Path, _ = s.trunc(l.Path, s.k()) // a path that grows round a loop of copies is cut: the walk ends
		if !seen[l] {
			seen[l] = true
			work = append(work, l)
		}
	}
	for len(work) > 0 {
		c := work[len(work)-1]
		work = work[:len(work)-1]
		if c != slot {
			out = append(out, sortedLocs(s.ptrAlias[c])...)
		}
		if w := wildCells(c.Path); w != c.Path {
			add(Loc{c.Root, w})
		}
		if len(s.copyOf) == 0 {
			continue
		}
		for i := 0; i <= len(c.Path); i++ {
			if i < len(c.Path) && c.Path[i] != '/' {
				continue
			}
			for _, src := range s.copyOf[Loc{c.Root, c.Path[:i]}] {
				nl := Loc{src.Root, src.Path + c.Path[i:]}
				add(nl)
				if v := nl.Root.V; v != nil && (v.Kind == sg.KParam || v.Kind == sg.KGlobal) {
					out = append(out, Loc{nl.Root, pathJoin(nl.Path, "*")})
				}
			}
		}
	}
	return out
}

// wildCells is the path with every element of a constant index or key taken as any element.
func wildCells(p string) string {
	if !hasIdxSeg(p) {
		return p
	}
	var b strings.Builder
	for i := 0; i < len(p); {
		seg, end := segAt(p, i)
		if isCellSeg(seg) {
			b.WriteString("/[]")
		} else {
			b.WriteString(p[i:end])
		}
		i = end
	}
	return b.String()
}

// resultCellAliases are the OutResult entries of a Go function that hands back a struct or an array by value: a field or an
// element of the result that a store in its own body put a parameter into as it is (`return page{p}`), so that the caller's
// copy of the result holds the caller's argument. As paramStoreAliases, it says nothing of the aliases that the function has
// from its callees, nor of a result that is handed back by pointer.
func (s *state) resultCellAliases() []AliasOut {
	type stored struct {
		slot  Loc
		param int
	}
	var stores []stored
	for _, in := range s.ptrStores {
		if in.Op != ir.OpFieldStore && in.Op != ir.OpIndexStore {
			continue
		}
		v := sg.Unboxed(storedValue(in)) // a parameter put into a field of an interface type is that parameter
		if !pointerLike(v) || v.Kind != sg.KParam {
			continue
		}
		if param, ok := s.paramRoot[own(v)]; ok {
			for _, slot := range s.slotsOf(in) {
				stores = append(stores, stored{slot, param})
			}
		}
	}
	if len(stores) == 0 {
		return nil
	}
	// the copies, by the root of what they are copied into
	copies := map[Root][]Loc{}
	for dst := range s.copyOf {
		copies[dst.Root] = append(copies[dst.Root], dst)
	}
	for _, dsts := range copies {
		sort.Slice(dsts, func(i, j int) bool { return s.lessLoc(dsts[i], dsts[j]) })
	}
	var out []AliasOut
	s.resultLocs(func(i int, r *sg.Value, l Loc) {
		if r.Class != ir.ClassStruct || !s.mayHoldPointer(r) {
			return
		}
		// the cells that the result is a copy of, each with the path of the result that it is
		type part struct {
			cell Loc
			path string
		}
		seen := map[part]bool{{l, ""}: true}
		work := []part{{l, ""}}
		for len(work) > 0 {
			c := work[len(work)-1]
			work = work[:len(work)-1]
			for _, st := range stores {
				if st.slot.Root == c.cell.Root && pathHasPrefix(st.slot.Path, c.cell.Path) {
					if path := c.path + st.slot.Path[len(c.cell.Path):]; path != "" {
						out = append(out, AliasOut{Kind: OutResult, Index: i, Path: path, Param: st.param})
					}
				}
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
	sort.Slice(out, func(i, j int) bool { return lessAliasOut(out[i], out[j]) })
	return dedupAliases(out)
}
