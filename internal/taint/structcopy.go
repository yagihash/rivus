package taint

import (
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A struct or an array held by value (Go).
//
// A copy of such a value takes the pointers inside it with it: what is written through a pointer in the copy (`g := h;
// g.first.v = x`, `h := twoP{a, b}` as a variable, a struct passed to a function) is written to the object that the original
// points to. The load of the value, and the step of a map range that gives it, registers its own cell as a copy of the cell it
// was loaded from (loadCopies, copyOf), and so does a store of it into a cell, whether the cell is a variable or is written through a pointer (`*a = *q`); what follows
// gives a load of a pointer out of the copy what the original holds. A function that hands back such a copy by pointer says so
// in its summary (copiedAliases), as does one that puts such a copy into a field of a parameter (paramCopyAliases).

// heldCopyPointees are the places that the pointer in slot points to beyond what ptrAlias says of the slot itself:
//   - what is said of any element, when the slot is in an element of a constant index or key (`[]S{{p}}` is stored as "[]"
//     and read as "[0]"),
//   - what the cells that the slot's cell is a copy of hold (a map's value, the result of a load that no variable keeps),
//   - for a copy of a cell that the function did not fill (a parameter, a package variable, an object that a call handed
//     back), which object the pointer points to is not known here, and it is named by the original's own path
//     ("<original>/<field>/*"), as a load of the original's field names it: a write there is a write to what the original's
//     field points to, and for a parameter the summary says that the caller's object is written.
func (s *state) heldCopyPointees(slot Loc) []Loc {
	if s.eng.prog.HasEnv || ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangGo {
		return nil
	}
	if len(s.copyOf) == 0 && collapseIdx(slot.Path) == slot.Path {
		return nil
	}
	own := s.ptrAlias[slot]
	var out []Loc
	for _, l := range s.heldReach(slot) {
		if _, ok := own[l]; !ok {
			out = append(out, l)
		}
	}
	return out
}

// heldStep are the cells that the walk goes on to from c, and what c itself says.
func (s *state) heldStep(c Loc) (direct, next []Loc) {
	direct = sortedLocs(s.ptrAlias[c])
	add := func(l Loc) {
		l.Path, _ = s.trunc(l.Root, l.Path, s.k()) // a path that grows round a loop of copies is cut: the walk ends
		next = append(next, l)
	}
	if w := collapseIdx(c.Path); w != c.Path {
		add(Loc{c.Root, w})
	}
	if len(s.copyOf) == 0 {
		return direct, next
	}
	for i := 0; i <= len(c.Path); i++ {
		if i < len(c.Path) && c.Path[i] != '/' {
			continue
		}
		for _, src := range s.copyOf[Loc{c.Root, c.Path[:i]}] {
			nl := Loc{src.Root, src.Path + c.Path[i:]}
			add(nl)
			if v := nl.Root.V; v != nil && (v.Kind == sg.KParam || v.Kind == sg.KFreeVar || v.Kind == sg.KGlobal || isCallResult(v) && v.Class != ir.ClassStruct) {
				direct = append(direct, Loc{nl.Root, pathJoin(nl.Path, "*")})
			}
		}
	}
	return direct, next
}

// heldReach is what root and the cells that the walk goes to from it say. It is kept for each cell until ptrAlias or copyOf
// changes (heldReached), and a cell that adds nothing to the one cell it goes on to shares that cell's list: a chain of
// copies, each of which is read or written, is walked once and not once from each of its cells. The cells of a loop of
// copies reach each other and have one list (the strongly connected components, Tarjan's algorithm without recursion).
// Past a limit (pastLimit) it says nothing; only the lists that are whole are kept. root is asked about only as far as
// the declared types allow it (typedPlace), so that the places that differ below that are walked and kept once.
func (s *state) heldReach(root Loc) []Loc {
	root = s.typedPlace(root)
	if r, ok := s.heldReached[root]; ok {
		return r
	}
	if s.heldReached == nil {
		s.heldReached = map[Loc][]Loc{}
	}
	type node struct {
		cell         Loc
		direct, next []Loc
		at           int // the next of next to look at
		index, low   int
	}
	open := map[Loc]*node{} // the cells that are seen and have no list yet
	var path, stack []*node
	steps := 0
	enter := func(c Loc) {
		n := &node{cell: c, index: len(open) + len(s.heldReached)}
		n.low = n.index
		n.direct, n.next = s.heldStep(c)
		open[c] = n
		path, stack = append(path, n), append(stack, n)
		steps++
	}
	enter(root)
	for len(path) > 0 {
		if s.pastLimit() {
			break
		}
		n := path[len(path)-1]
		if n.at < len(n.next) {
			c := n.next[n.at]
			n.at++
			if _, done := s.heldReached[c]; done {
				continue
			}
			if m := open[c]; m != nil {
				n.low = min(n.low, m.index)
			} else {
				enter(c)
			}
			continue
		}
		path = path[:len(path)-1]
		if len(path) > 0 {
			p := path[len(path)-1]
			p.low = min(p.low, n.low)
		}
		if n.low != n.index {
			continue
		}
		i := len(stack) - 1
		for stack[i] != n {
			i--
		}
		comp := stack[i:]
		stack = stack[:i]
		var lists [][]Loc // the different lists that the component is made of
		add := func(l []Loc) {
			if len(l) > 0 && (len(lists) == 0 || &lists[len(lists)-1][0] != &l[0]) {
				lists = append(lists, l)
			}
		}
		for _, m := range comp {
			add(m.direct)
			for _, c := range m.next {
				add(s.heldReached[c]) // nil for a cell of this component
			}
		}
		var res []Loc
		switch len(lists) {
		case 0:
		case 1:
			res = lists[0]
		default:
			for _, l := range lists {
				if s.pastLimit() {
					// a list with a part missing is not kept: the cells of this component, and those above, have none
					s.eng.heldSteps.Add(int64(steps))
					return nil
				}
				res = append(res, l...)
			}
			steps += len(res)
			slices.SortFunc(res, cmpLoc)
			res = slices.Compact(res)
		}
		for _, m := range comp {
			s.heldReached[m.cell] = res
			delete(open, m.cell)
		}
	}
	s.eng.heldSteps.Add(int64(steps))
	return s.heldReached[root]
}

// resultCellAliases are the OutResult entries of a Go function that hands back a struct or an array by value: a field or an
// element of the result that a store in its own body put a parameter into as it is (`return page{p}`), so that the caller's
// copy of the result holds the caller's argument. Of the aliases that the function has from its callees it says only those of
// a struct that a call handed back and that the result is a copy of (`return newPage(p)`), and nothing of a result that is handed
// back by pointer or as an interface of one (constructorAliases).
func (s *state) resultCellAliases(g *heldGraph) []AliasOut {
	type stored struct {
		slot  Loc
		param int
		tpath string
	}
	var stores []stored
	for _, in := range s.ptrStores {
		if in.Op != ir.OpFieldStore && in.Op != ir.OpIndexStore {
			continue
		}
		v := sg.Unboxed(storedValue(in))        // a parameter put into a field of an interface type is that parameter
		params, tpath := s.ifaceParams(v), "/*" // as madeAliases: what the interface refers to
		if pointerLike(v) && v.Kind == sg.KParam {
			params, tpath = []*sg.Value{v}, ""
		}
		for _, p := range params {
			if param, ok := s.paramRoot[own(p)]; ok {
				for _, slot := range s.slotsOf(in) {
					stores = append(stores, stored{slot, param, tpath})
				}
			}
		}
	}
	if len(stores) == 0 && len(s.aliasCalls) == 0 {
		return nil
	}
	var out []AliasOut
	s.resultParts(func(i int, cell Loc, path string) {
		// what a call handed back and the result is a copy of: what its callee's summary says it holds
		if isCallResult(cell.Root.V) {
			for _, a := range s.heldParams(g, cell, path, cell.Root) {
				a.Kind, a.Index = OutResult, i
				out = append(out, a)
			}
		}
		for _, st := range stores {
			if st.slot.Root == cell.Root && pathHasPrefix(st.slot.Path, cell.Path) {
				if at := path + st.slot.Path[len(cell.Path):]; at != "" {
					out = append(out, AliasOut{Kind: OutResult, Index: i, Path: at, Param: st.param, TPath: st.tpath})
				}
			}
		}
	})
	sort.Slice(out, func(i, j int) bool { return lessAliasOut(out[i], out[j]) })
	return dedupAliases(out)
}

// resultParts calls f with each cell that a struct or an array handed back by value, one that may hold a pointer, is a copy of
// (the cell that is returned, and what was copied into it or into a part of it), with the index of the result and the path of
// the result that the cell is.
func (s *state) resultParts(f func(i int, cell Loc, path string)) {
	walk := s.copyWalk()
	s.resultLocs(func(i int, r *sg.Value, l Loc) {
		// a struct handed back by value, or in an interface (a copy of it, ifaceBoxes)
		var whole []Loc
		if r.Class == ir.ClassStruct && s.mayHoldPointer(r) {
			whole = []Loc{l}
		}
		for _, b := range s.ifaceBoxes(r) {
			whole = append(whole, Loc{own(b), ""})
		}
		walk(whole, func(cell Loc, path string) { f(i, cell, path) })
	})
}

// copyWalk is the walk back along the copies: it calls f with each of the cells in whole (at the path "") and with each cell
// that was copied into one of them, or into a part of one, with the path below whole that the cell is.
func (s *state) copyWalk() func(whole []Loc, f func(cell Loc, path string)) {
	// the copies, by the root of what they are copied into
	copies := map[Root][]Loc{}
	for dst := range s.copyOf {
		copies[dst.Root] = append(copies[dst.Root], dst)
	}
	for _, dsts := range copies {
		sort.Slice(dsts, func(i, j int) bool { return s.lessLoc(dsts[i], dsts[j]) })
	}
	return func(whole []Loc, f func(cell Loc, path string)) {
		type part struct {
			cell Loc
			path string
		}
		seen := map[part]bool{}
		var work []part
		for _, c := range whole {
			seen[part{c, ""}] = true
			work = append(work, part{c, ""})
		}
		for len(work) > 0 {
			c := work[len(work)-1]
			work = work[:len(work)-1]
			f(c.cell, c.path)
			for _, dst := range copies[c.cell.Root] {
				if !pathHasPrefix(dst.Path, c.cell.Path) {
					continue
				}
				path, _ := s.trunc(unknownRoot, c.path+dst.Path[len(c.cell.Path):], s.k())
				for _, src := range s.copyOf[dst] {
					if next := (part{src, path}); !seen[next] {
						seen[next] = true
						work = append(work, next)
					}
				}
			}
		}
	}
}

// copiedAliases gives the aliasCopy entries of an object of a Go function that hands it back, or a pointer to it, at the path
// above of the results of these indexes: the object, or the part Path of it, is a copy of the struct that is at TPath of a
// parameter (`a := new(T); *a = *p; return a`), so the pointers inside it are those of the original. A copy in an element of a
// list (`[]T{*p}`) is said only of an original that is not itself an element of a list or a map: of the elements of a clone or
// of a loop over them, each would be given the pointers of every original. The elements of a list literal are one place, so
// each of them is given the pointers of every original that the literal holds, as inside the function itself.
func (s *state) copiedAliases() func(from Loc, above string, indexes []int) []AliasOut {
	if len(s.copyOf) == 0 {
		return func(Loc, string, []int) []AliasOut { return nil }
	}
	walk := s.copyWalk()
	return func(from Loc, above string, indexes []int) []AliasOut {
		var out []AliasOut
		walk([]Loc{from}, func(cell Loc, below string) {
			path := above + below
			param, ok := s.paramRoot[cell.Root]
			// in an object that the result points to (above), the list may be in a field of it
			inElement := elementOfParam(path) || above != "" && strings.Contains(path, "[")
			if !ok || cell.Root.V.Kind != sg.KParam || inElement && strings.Contains(cell.Path, "[") {
				return
			}
			spare := spareNot
			if elementOfParam(path) {
				spare = spareCopied // cut first at maxAliasOuts, as a copy in an object that the result points to is
			}
			for _, i := range indexes {
				out = append(out, AliasOut{Kind: aliasCopy, Index: i, Path: path, Param: param, TPath: cell.Path, Spare: spare})
			}
		})
		return out
	}
}

// paramCopyAliases are the aliasParamCopy entries of a Go function for a field of a parameter that a copy of a struct of
// another parameter was put into (`a.in = r.in`, `a.in = h` with h passed by value), by the function itself or by a function
// that it calls: they are read from copyOf. A parameter's own struct copied within it is left out, and an element of a
// parameter, as for a pointer that is stored (paramStoreAliases).
func (s *state) paramCopyAliases() []AliasOut {
	var dsts []Loc
	for dst := range s.copyOf {
		if _, ok := s.paramRoot[dst.Root]; ok && dst.Root.V.Kind == sg.KParam && dst.Path != "" && !elementOfParam(dst.Path) {
			dsts = append(dsts, dst)
		}
	}
	if len(dsts) == 0 {
		return nil
	}
	slices.SortFunc(dsts, cmpLoc)
	copied := s.copiedAliases()
	var out []AliasOut
	for _, dst := range dsts {
		into := s.paramRoot[dst.Root]
		for _, a := range copied(dst, dst.Path, []int{into}) {
			if a.Param != into {
				a.Kind, a.Spare = aliasParamCopy, spareParamCopied // cut first at maxAliasOuts
				out = append(out, a)
			}
		}
	}
	return out // (boundAliases sorts them)
}

// copiedPartAliases are the OutResult entries of the objects that a Go function hands back by pointer (madeResults) for what was
// put into them by a copy of a struct that the function made: `v := V{m: M{o}}; return &v` builds the literal in cells of its
// own and copies them, so the parameter is stored in a cell that the returned object is a copy of, not in the object.
func (s *state) copiedPartAliases(g *heldGraph, made map[Root][]int) []AliasOut {
	if len(s.copyOf) == 0 {
		return nil
	}
	walk := s.copyWalk()
	var out []AliasOut
	for _, root := range slices.SortedFunc(maps.Keys(made), func(a, b Root) int { return cmpLoc(Loc{a, ""}, Loc{b, ""}) }) {
		walk([]Loc{{root, ""}}, func(cell Loc, path string) {
			// (a copy of a parameter's struct is copiedAliases')
			if cell.Root == root || !s.madeInside(cell.Root) {
				return
			}
			out = append(out, asResults(s.heldParams(g, cell, path, cell.Root), made[root])...)
		})
	}
	return out
}
