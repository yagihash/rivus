package goir

import (
	"go/types"
	"sort"

	"golang.org/x/tools/go/ssa"

	"github.com/yagihash/rivus/internal/ir"
)

// box takes what a conversion of v to an interface or to unsafe.Pointer lets be written with no instruction showing it
// (ir.BoxedWrite), where v is a pointer: all that the data it points to reaches, by the walk of reachSet without the methods,
// into each of the sets. What it points to itself is decided on the IR, which knows a variable of the function
// (taint/keyindex_heldaddr.go), but for a generic named pointer type, whose name does not say that it is one. A value that is
// no pointer is left out: a callee that writes through a slice it is given is taken by what is said of the call, and most of
// what is given by value is only read (json.Marshal, fmt.Println).
func (w *unseenWriters) box(v ssa.Value, sets ...*reachSet) {
	p, ok := v.Type().Underlying().(*types.Pointer)
	if !ok {
		return
	}
	named, ok := types.Unalias(v.Type()).(*types.Named)
	generic := ok && named.TypeArgs().Len() > 0 && !isVariable(v)
	for _, set := range sets {
		if generic {
			set.note(set.elems, p.Elem())
		}
		set.reach(p.Elem())
	}
}

// newDataSet is a reachSet of what the data of a value holds.
func newDataSet() reachSet {
	s := newReachSet()
	s.dataOnly, s.elems, s.pointees = true, map[string]bool{}, map[string]bool{}
	return s
}

// isVariable says whether v is the address of a variable of the function, under the conversions of its type.
func isVariable(v ssa.Value) bool {
	for c, ok := v.(*ssa.ChangeType); ok; c, ok = v.(*ssa.ChangeType) {
		v = c.X
	}
	_, local := v.(*ssa.Alloc)
	return local
}

// boxedWrites lists what box found, by what seal goes by: a conversion to an interface lets reflection write what it reaches
// without passing an unexported field, all of it where the program goes past reflection, and unsafe.Pointer reaches all. A
// type that is behind a pointer and also an element is held.
func (w *unseenWriters) boxedWrites() []ir.BoxedWrite {
	boxed := &w.reflectedData
	if w.pastReflect {
		boxed = &w.boxedData
	}
	held := map[string]bool{}
	for _, set := range []*reachSet{boxed, &w.unsafeData} {
		for name := range set.pointees {
			held[name] = held[name] || set.elems[name]
		}
		for name := range set.elems {
			held[name] = true
		}
	}
	var out []ir.BoxedWrite
	for name, h := range held {
		out = append(out, ir.BoxedWrite{Type: ir.TypeID(name), Held: h})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Type < out[j].Type })
	return out
}
