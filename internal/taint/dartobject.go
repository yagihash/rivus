package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A Dart object made by a constructor of the project is a cell of the function that made it (cellorder.go) when nothing
// else can hold it: the constructor lets `this` go nowhere but its result (ctorKeepsThis), and the function only loads and
// stores its fields or hands it to a function that overwrites a field of it, or that returns it and keeps it to itself
// (addressStays). The call
// of the constructor is then the instruction that writes the fields the constructor sets (its summary is applied at the
// call), so a later overwrite (strong.go) takes away what it wrote.

// dartObjectCall reports whether the instruction is a static call of a constructor of the project, in a Dart function,
// whose result is an object that no other code holds.
func (s *state) dartObjectCall(in *sg.Instr) bool {
	if in.Op != ir.OpCall || len(in.Dsts) != 1 || ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart || !pointerLike(in.Dsts[0]) {
		return false
	}
	c := in.Callee
	if c == nil || c.Kind != ir.CalleeStatic || in.Static == nil || len(in.Bindings) > 0 || len(in.Static.FreeVars) > 0 {
		return false
	}
	return s.eng.ctorKeepsThis(in.Static)
}

// ctorKeepsThis reports whether the function allocates one object, returns it, and does nothing else with the object but
// store to and load from its fields (memoized: it depends on the function alone).
func (e *Engine) ctorKeepsThis(fn *sg.Func) bool {
	if v, ok := e.ctorKept.Load(fn); ok {
		return v.(bool)
	}
	ok := computeCtorKeepsThis(fn)
	e.ctorKept.Store(fn, ok)
	return ok
}

func computeCtorKeepsThis(fn *sg.Func) bool {
	var alloc *sg.Value
	for _, b := range fn.Blocks {
		for _, ed := range b.Edges {
			if ed.Kind == ir.EdgeException || ed.Kind == ir.EdgeDefer {
				return false
			}
		}
		for _, in := range b.Instrs {
			if in.Op == ir.OpAlloc && len(in.Dsts) == 1 {
				if alloc != nil {
					return false
				}
				alloc = in.Dsts[0]
			}
		}
	}
	if alloc == nil || !pointerLike(alloc) {
		return false
	}
	uses := useIndexOf(fn)
	seen := map[*sg.Value]bool{}
	work := []*sg.Value{alloc}
	for len(work) > 0 {
		x := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[x] {
			continue
		}
		seen[x] = true
		for _, u := range uses[x] {
			switch u.Op {
			case sg.OpReturn:
				continue
			case ir.OpCopy:
				work = append(work, u.Dsts...)
				continue
			case ir.OpFieldLoad, ir.OpFieldStore:
				if len(u.Args) > 0 && u.Args[0] == x && !hasValue(u.Args[1:], x) {
					continue
				}
			}
			return false
		}
	}
	// the object is what every return returns: a subclass's constructor allocates its own object and returns the result of its
	// super constructor, which may let `this` out
	for _, b := range fn.Blocks {
		if n := len(b.Instrs); n > 0 && b.Instrs[n-1].Op == sg.OpReturn {
			r := b.Instrs[n-1]
			if len(r.Args) != 1 || !seen[r.Args[0]] {
				return false
			}
		}
	}
	return true
}
