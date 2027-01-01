package goir

import (
	"go/types"
	"sort"

	"golang.org/x/tools/go/ssa"

	"github.com/yagihash/rivus/internal/ir"
)

// box takes what a conversion of v to an interface or to unsafe.Pointer lets be written with no instruction showing it
// (ir.BoxedWrite), where v is a pointer: all that the data it points to reaches, by the walk of reachSet without the methods
// (w.data). What it points to itself is decided on the IR, which knows a variable of the function (taint/keyindex_heldaddr.go),
// but for a generic named pointer type, whose name does not say that it is one. A value that is no pointer is left out: a
// callee that writes through a slice it is given is taken by what is said of the call, and most of what is given by value is
// only read (json.Marshal, fmt.Println).
func (w *unseenWriters) box(v ssa.Value) {
	p, ok := v.Type().Underlying().(*types.Pointer)
	if !ok {
		return
	}
	if named, ok := types.Unalias(v.Type()).(*types.Named); ok && named.TypeArgs().Len() > 0 && !isVariable(v) {
		w.data.elems[typeString(p.Elem())] = true
	}
	w.data.reach(p.Elem())
}

// isVariable says whether v is the address of a variable of the function, under the conversions of its type.
func isVariable(v ssa.Value) bool {
	for c, ok := v.(*ssa.ChangeType); ok; c, ok = v.(*ssa.ChangeType) {
		v = c.X
	}
	_, local := v.(*ssa.Alloc)
	return local
}

// boxedWrites lists what box found. A type behind a pointer that is also an element is held.
func (w *unseenWriters) boxedWrites() []ir.BoxedWrite {
	var out []ir.BoxedWrite
	for name := range w.data.elems {
		out = append(out, ir.BoxedWrite{Type: ir.TypeID(name), Held: true})
	}
	for name := range w.data.pointees {
		if !w.data.elems[name] {
			out = append(out, ir.BoxedWrite{Type: ir.TypeID(name)})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Type < out[j].Type })
	return out
}
