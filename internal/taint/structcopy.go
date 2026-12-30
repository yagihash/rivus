package taint

import (
	"slices"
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
//   - for a copy of a cell that the function did not make (a parameter), which object the pointer points to is not known here,
//     and it is named by the original's own path ("<original>/<field>/*"), so that the summary says that the caller's object
//     is written.
func (s *state) heldCopyPointees(slot Loc) []Loc {
	if s.eng.prog.HasEnv || ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangGo {
		return nil
	}
	if len(s.copyOf) == 0 && wildCells(slot.Path) == slot.Path {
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
		l.Path, _ = s.trunc(l.Path, s.k()) // a path that grows round a loop of copies is cut: the walk ends
		next = append(next, l)
	}
	if w := wildCells(c.Path); w != c.Path {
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
			if v := nl.Root.V; v != nil && (v.Kind == sg.KParam || v.Kind == sg.KGlobal) {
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
func (s *state) heldReach(root Loc) []Loc {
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
