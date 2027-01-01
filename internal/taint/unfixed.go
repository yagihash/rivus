package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A write is not told apart from the others where the place it names is not fixed, although the cells are: a constant index
// of an array or a slice whose elements the function moves within it (a swap, a copy or an append onto itself), and what is
// written through a pointer that walks a linked structure (x = x.next). The cells are weak (nothing is taken out of them),
// so what was in "[0]" before a swap is still found there, and which node the walking pointer is at is not told. The flows
// are kept, and these writes have a note. Both are found from the instructions of the function before the fixed point, so
// that the notes do not depend on the order in which the cells are filled. Nothing is said of an array that a called function
// or a model moves (mixElems), nor of one that the caller wrote and this function moves. Rust is not looked at.

const (
	movedElemsDetail = "the elements of this array or list are moved within it (a swap, a copy or an append onto itself), so which " +
		"element an index names is not told apart"
	walkedPointerDetail = "this write is through a pointer that walks a linked structure (x = x.next): which object it points to " +
		"depends on the number of steps, and rivus takes it to be any of them"
)

// findUnfixed fills s.movedArrays and s.walkers. It needs the locations of the values (prepareLocs).
func (s *state) findUnfixed() {
	if ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangRust {
		return
	}
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			switch {
			case in.Op == ir.OpIndexStore && len(in.Args) == 3:
				for _, from := range elementSources(in.Args[2], map[*sg.Value]bool{}) {
					s.markMoved(in.Args[0], from)
				}
			case in.Op == ir.OpCall && in.Callee != nil && len(in.Args) == 2 &&
				(in.Callee.Symbol == "builtin.copy" || in.Callee.Symbol == "builtin.append"):
				s.markMoved(in.Args[0], in.Args[1])
			}
			if in.Op == sg.OpPhi && len(in.Dsts) == 1 && walks(in.Dsts[0]) {
				if s.walkers == nil {
					s.walkers = map[*sg.Value]bool{}
				}
				s.walkers[in.Dsts[0]] = true
			}
		}
	}
}

// elementSources is the arrays that the value v may have been read out of as an element.
func elementSources(v *sg.Value, seen map[*sg.Value]bool) []*sg.Value {
	if v == nil || v.Instr == nil || seen[v] {
		return nil
	}
	seen[v] = true
	in := v.Instr
	switch in.Op {
	case ir.OpIndexLoad:
		return []*sg.Value{in.Args[0]}
	case ir.OpCopy, sg.OpPhi:
		var out []*sg.Value
		for _, a := range in.Args {
			out = append(out, elementSources(a, seen)...)
		}
		return out
	}
	return nil
}

// markMoved records the arrays that both dst and src refer to: elements of them go from one place in them to another.
func (s *state) markMoved(dst, src *sg.Value) {
	arrays := func(v *sg.Value) []Loc {
		out := slices.Clone(s.locs(v))
		for i := range out {
			out[i].Path, _ = normPath(out[i].Path)
		}
		return out
	}
	from := arrays(src)
	for _, l := range arrays(dst) {
		if slices.Contains(from, l) {
			if s.movedArrays == nil {
				s.movedArrays = map[Root][]string{}
			}
			if !slices.Contains(s.movedArrays[l.Root], l.Path) {
				s.movedArrays[l.Root] = append(s.movedArrays[l.Root], l.Path)
			}
		}
	}
}

// inMovedArray reports whether l is in an element that has a constant index, of an array whose elements are moved.
func (s *state) inMovedArray(l Loc) bool {
	for _, p := range s.movedArrays[l.Root] {
		if rest, ok := strings.CutPrefix(l.Path, p); ok && strings.HasPrefix(rest, "/") {
			if seg, _ := segAt(rest, 0); isIdxSeg(seg) {
				return true
			}
		}
	}
	return false
}

// walks reports whether the φ v is a pointer that walks: one of the values that come into it is read through itself.
func walks(v *sg.Value) bool {
	type visit struct {
		w      *sg.Value
		loaded bool
	}
	seen := map[visit]bool{}
	var back func(w *sg.Value, loaded bool) bool
	back = func(w *sg.Value, loaded bool) bool {
		if w == v {
			return loaded
		}
		if w == nil || w.Instr == nil || seen[visit{w, loaded}] {
			return false
		}
		seen[visit{w, loaded}] = true
		in := w.Instr
		switch in.Op {
		case ir.OpLoad, ir.OpFieldLoad, ir.OpIndexLoad:
			loaded = true
		case ir.OpCopy, ir.OpAddrOf, sg.OpPhi:
		default:
			return false
		}
		if in.Op == sg.OpPhi {
			return slices.ContainsFunc(in.Args, func(a *sg.Value) bool { return back(a, loaded) })
		}
		return len(in.Args) > 0 && back(in.Args[0], loaded)
	}
	return v.IsPointerLike() && slices.ContainsFunc(v.Instr.Args, func(a *sg.Value) bool { return back(a, false) })
}

// walkedStore reports whether in writes through a pointer that walks: to what it points to, or to a field or an element
// of that.
func (s *state) walkedStore(in *sg.Instr) bool {
	switch in.Op {
	case ir.OpStore, ir.OpFieldStore, ir.OpIndexStore:
		return len(in.Args) > 0 && s.walksTo(in.Args[0])
	}
	return false
}

// walksTo reports whether the address v is, or is a field of, what a walking pointer points to.
func (s *state) walksTo(v *sg.Value) bool {
	for i := 0; v != nil && i < 8; i++ {
		if s.walkers[v] {
			return true
		}
		if v.Instr == nil || (v.Instr.Op != ir.OpAddrOf && v.Instr.Op != ir.OpCopy) || len(v.Instr.Args) == 0 {
			return false
		}
		v = v.Instr.Args[0]
	}
	return false
}

// withUnfixedNote is the reason of a write to l with the notes of a place that is not fixed. w is not changed.
func (s *state) withUnfixedNote(w *why, l Loc) *why {
	if w == nil {
		return w
	}
	kind, detail := "", ""
	switch {
	case s.walkedWrite && !hasKind(w.notes(), KindPointerAlias):
		kind, detail = KindPointerAlias, walkedPointerDetail
	case s.movedArrays != nil && !hasKind(w.notes(), KindContainerImprecision) && s.inMovedArray(l):
		kind, detail = KindContainerImprecision, movedElemsDetail
	default:
		return w
	}
	c := *w
	c.rare = w.copyRare()
	c.setNotes(appendNote(c.notes(), s.pathNote(kind, detail, w.pos.pos())))
	return &c
}
