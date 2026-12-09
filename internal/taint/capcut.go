package taint

import (
	"sort"
	"strings"
	"sync"

	"github.com/yagihash/rivus/internal/ir"
)

// A write that a callee makes through a closure, deep in a field of a field, is cut at depth -k, and the step of the captured
// object that tells where it goes is below the cut (capCutMirror). The cut loses what was below it, so a state remembers the
// name of the last field that the cut dropped (cutNames), the output of the summary carries it (Output.CutNames), and
// capCutMirror writes only to the captured objects whose class has a field of that name: `st.last = msg` in a closure is not
// a write to the `limit` of the guard that was captured next to it.
//
// An empty name stands for a cut that dropped no field to name (an element, a captured variable, a path that is not a
// field): the write may be to anything that was captured, as before the names were kept.

// cutName is the name of the last field among the steps that a cut dropped (full is the path before the cut, kept the path after it). It
// is "" when there is none.
func cutName(full, kept string) string {
	if len(full) <= len(kept) {
		return ""
	}
	segs := strings.Split(full[len(kept):], "/")
	for i := len(segs) - 1; i >= 0; i-- {
		if isFieldSeg(segs[i]) {
			return segs[i]
		}
	}
	return ""
}

// isFieldSeg says whether a step names a field: not an element ("*", "[]", "[k]"), not a captured value (/cap:), not a view.
func isFieldSeg(seg string) bool {
	if seg == "" || seg == "*" || seg == "[]" || strings.HasPrefix(seg, "cap:") || strings.HasPrefix(seg, "[") {
		return false
	}
	c := seg[0]
	return c == '_' || c == '$' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// noteCut records the name that the cut of the write at full to kept dropped (Dart only: the captured objects of the closures that
// capCutMirror writes to are the ones of its function values).
func (s *state) noteCut(full, kept string, root Root, e Elem) {
	if s.fn == nil || !isDartFunc(s.fn.ID) {
		return
	}
	if s.cutNames == nil {
		s.cutNames = map[cutKey]map[string]bool{}
		s.cutCells = map[Loc]bool{}
	}
	l := Loc{root, kept}
	s.cutCells[l] = true
	k := cutKey{l, e}
	m := s.cutNames[k]
	if m == nil {
		m = map[string]bool{}
		s.cutNames[k] = m
	}
	m[cutName(full, kept)] = true
}

// cutKey is an element at a cell that a write was cut to.
type cutKey struct {
	l Loc
	e Elem
}

// cutNamesOf are the names of the cut writes of the element e to the cell l, sorted: "" among them says that one of them named no
// field. Nothing says the write was not cut. An element that is not found although its cell was cut (it is made of another one: see
// elemsOf) is given "": it may be anywhere.
func (s *state) cutNamesOf(l Loc, e Elem) []string {
	m := s.cutNames[cutKey{l, e}]
	if len(m) == 0 {
		if s.cutCells[l] {
			return []string{""}
		}
		return nil
	}
	out := make([]string, 0, len(m))
	for n := range m {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// unionNames is the sorted union of two sets of names.
func unionNames(a, b []string) []string {
	if len(b) == 0 {
		return a
	}
	if len(a) == 0 {
		return b
	}
	m := map[string]bool{}
	for _, n := range a {
		m[n] = true
	}
	for _, n := range b {
		m[n] = true
	}
	out := make([]string, 0, len(m))
	for n := range m {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// fieldIndex is the fields that the instructions of the program use on a value of each type.
type fieldIndex struct {
	once   sync.Once
	byType map[ir.TypeID]map[string]bool
}

// hasField says whether the object at t may have a field named one of names: it does when there is no name (the write was not cut),
// when a name is "", when the root is not a
// value of a type that the instructions read or write a field of (or one of its related types), or when t is below the root.
func (s *state) hasField(t Loc, names []string) bool {
	if len(names) == 0 || t.Path != "" || t.Root.V == nil || t.Root.V.Type == "" {
		return true
	}
	for _, n := range names {
		if n == "" {
			return true
		}
	}
	e := s.eng
	e.fields.once.Do(func() {
		e.fields.byType = map[ir.TypeID]map[string]bool{}
		for _, fn := range e.prog.Funcs {
			for _, b := range fn.Blocks {
				for _, in := range b.Instrs {
					if in.IR == nil || in.IR.Field == "" || (in.Op != ir.OpFieldLoad && in.Op != ir.OpFieldStore) || len(in.Args) == 0 || in.Args[0] == nil {
						continue
					}
					ty := in.Args[0].Type
					if e.fields.byType[ty] == nil {
						e.fields.byType[ty] = map[string]bool{}
					}
					e.fields.byType[ty][in.IR.Field] = true
				}
			}
		}
	})
	known := false
	for ty, fs := range e.fields.byType {
		if ty != t.Root.V.Type && !e.prog.IR.IsSubtype(ty, t.Root.V.Type) && !e.prog.IR.IsSubtype(t.Root.V.Type, ty) {
			continue
		}
		known = true
		for _, n := range names {
			if fs[n] {
				return true
			}
		}
	}
	return !known
}
