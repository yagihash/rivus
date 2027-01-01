package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A variable whose address is handed to other code (`fill(&x)`) is no cell of cellorder.go: whoever holds the address may
// write it from where this function does not see. A store to the variable by name still overwrites it for as long as no
// other code runs: in `fill(&x); x = "k"; sink(x)` the read sees "k" only, and after `x = "k"; refill()` it may again see
// anything. So such a variable is a cell of a narrower kind: an element is left out only of a load of the variable
// by name (not through a pointer, which may hold the variable of an earlier iteration of a loop),
// where every way from the write to the read goes through a store by name, and no way back from the read to that store
// meets an instruction that runs other code, or a place where an `async` function suspends (`await f` runs other code with no
// call of its own). A variable that a closure captures, and every variable of a function that
// starts a goroutine, is left as it is: the other code runs beside the function.

// madeBy is the value that v is a copy of (itself for one that is no copy): the variable or the object that a store by name
// names.
func madeBy(v *sg.Value) *sg.Value {
	for i := 0; i < 8 && v.Instr != nil && v.Instr.Op == ir.OpCopy && len(v.Instr.Args) == 1; i++ {
		v = v.Instr.Args[0]
	}
	return v
}

// addEscapedCells adds the escaped variables that the function writes by name twice or more (one write overwrites nothing
// of the function's own that it could be asked about), and the escaped Dart objects of cellorder.go (dartObjectCall) that
// it writes a field of: the constructor's call is their first write.
func (s *state) addEscapedCells(cells map[Root]*cellWrites) map[Root]*cellWrites {
	writes := map[*sg.Value]int{}
	captured := map[*sg.Value]bool{}
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			switch in.Op {
			case ir.OpStore, ir.OpFieldStore:
				if len(in.Args) == 2 {
					writes[madeBy(in.Args[0])]++
				}
			case ir.OpMakeClosure:
				for _, a := range in.Args {
					captured[madeBy(a)] = true
				}
			case ir.OpCall:
				if in.IR != nil && in.IR.Go {
					return cells
				}
			}
		}
	}
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			least := 2
			switch {
			case in.Op == ir.OpAlloc && len(in.Dsts) == 1:
			case s.dartObjectCall(in):
				least = 1
			default:
				continue
			}
			v := in.Dsts[0]
			if writes[v] < least || captured[v] || cells[own(v)] != nil {
				continue
			}
			if cells == nil {
				cells = map[Root]*cellWrites{}
			}
			cells[own(v)] = &cellWrites{escaped: v}
		}
	}
	return cells
}

// escapedOverwritten is unseenAtRead for an escaped variable: only a load leaves an element out (a call reads after code of
// its own has run).
func (s *state) escapedOverwritten(c *cellWrites, path string, w *elemWriters) bool {
	r := s.order.readAt
	if (r.Op != ir.OpLoad && r.Op != ir.OpFieldLoad) || madeBy(r.Args[0]) != c.escaped || !s.storedSinceOtherCode(c, path, r) {
		return false
	}
	for in := range w.by {
		// a write that cannot run before the read is kept: the address may be written at other times than where it is seen
		if in == r || !s.canRunBefore(in, r) || !s.overwritten(c, path, in, r) {
			return false
		}
	}
	return true
}

// storedSinceOtherCode reports whether every way back from r meets a store by name of the element (or the entry of the
// function) before it meets an instruction that runs other code or a block that suspends.
func (s *state) storedSinceOtherCode(c *cellWrites, path string, r *sg.Instr) bool {
	return storedBack(c, path, r, func(in *sg.Instr) bool { return !runsNoOtherCode(in) })
}

// storedBack reports whether every way back from r meets a strong store of the element (or the entry of the function) before
// it meets an instruction that stops reports or a block that suspends.
func storedBack(c *cellWrites, path string, r *sg.Instr, stops func(*sg.Instr) bool) bool {
	stores := map[*sg.Instr]bool{}
	for _, k := range c.strong {
		if pathHasPrefix(path, k.path) {
			stores[k.in] = true
		}
	}
	if len(stores) == 0 {
		return false
	}
	type start struct {
		b  *sg.Block
		to int // the instructions before this index are looked at
	}
	seen := map[*sg.Block]bool{}
	work := []start{{r.Block, r.Index}}
	for len(work) > 0 {
		st := work[len(work)-1]
		work = work[:len(work)-1]
		stored := false
		for i := st.to - 1; i >= 0 && !stored; i-- {
			in := st.b.Instrs[i]
			if stored = stores[in]; !stored && stops(in) {
				return false
			}
		}
		if stored {
			continue
		}
		for _, p := range st.b.Preds {
			if p.Suspends {
				return false
			}
			if !seen[p] {
				seen[p] = true
				work = append(work, start{p, len(p.Instrs)})
			}
		}
	}
	return true
}

// runsNoOtherCode reports whether the instruction only moves or computes values: no call (a channel operation is one), and
// nothing that rivus does not model.
func runsNoOtherCode(in *sg.Instr) bool {
	switch in.Op {
	case sg.OpPhi, sg.OpJump, sg.OpBranch, ir.OpConst, ir.OpParam, ir.OpCopy, ir.OpUnop, ir.OpBinop, ir.OpConvert, ir.OpTypeAssert,
		ir.OpAlloc, ir.OpLoad, ir.OpStore, ir.OpAddrOf, ir.OpFieldLoad, ir.OpFieldStore, ir.OpIndexLoad, ir.OpIndexStore,
		ir.OpGlobalLoad, ir.OpGlobalStore, ir.OpMakeClosure:
		return true
	}
	return false
}
