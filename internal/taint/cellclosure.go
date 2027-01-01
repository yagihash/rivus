package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A variable that a closure captures is a cell that keeps its address (cellorder.go) when the closure only reads it and is
// only called where it is made:
//
//   - the closure reads the captured variable (a load, a field load, an index load, an address derived from it) and does not
//     write it, give it to a call, store it, return it or capture it again: the cell is not written but where this function
//     writes it;
//   - every use of the closure value is a call of it, right here and not in a goroutine: the closure reads the cell where
//     that call is, and nowhere else. A deferred call reads when the function is left (deferexit.go).
//
// A closure that writes the variable as well leaves only the order of deferred calls to look at (deferorder.go).
//
// The call is then the read of the cell: `x := source(); f := func() int { return x }; x = 20; r := f()` does not see the
// source, for the store of 20 runs before the call on every way to it (strong.go). The decision is made from the
// instructions alone, so it is the same in every pass and every run.

// closureKeepsCell reports whether the make_closure instruction u, which binds the address x of a variable, leaves the cell
// of x in order: see above. With stores, the closure may store through the address too (deferorder.go).
func (s *state) closureKeepsCell(u *sg.Instr, x *sg.Value, stores bool) bool {
	if u.IR == nil || u.IR.Func == "" || len(u.Dsts) != 1 {
		return false
	}
	fn := s.eng.prog.ByID[string(u.IR.Func)]
	if fn == nil || len(u.Args) != len(fn.FreeVars) {
		return false
	}
	for i, a := range u.Args {
		if a == x && !usedThrough(fn, fn.FreeVars[i], stores) {
			return false
		}
	}
	v := u.Dsts[0]
	for _, c := range s.uses()[v] {
		if c.Op != ir.OpCall || c.Callee == nil || c.Callee.Kind != ir.CalleeValue || c.IR == nil || c.IR.Go ||
			len(c.Args) == 0 || c.Args[0] != v || hasValue(c.Args[1:], v) {
			return false
		}
	}
	return true
}

// onlyLoaded reports whether every use of the free variable fv (an address) in fn is a read through it, or through an address
// derived from it.
func onlyLoaded(fn *sg.Func, fv *sg.Value) bool { return usedThrough(fn, fv, false) }

// usedThrough is onlyLoaded; with stores, a write through fv or an address derived from it is let through as well.
func usedThrough(fn *sg.Func, fv *sg.Value, stores bool) bool {
	use := usesIn(fn)
	seen := map[*sg.Value]bool{}
	work := []*sg.Value{fv}
	for len(work) > 0 {
		x := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[x] {
			continue
		}
		seen[x] = true
		for _, u := range use[x] {
			if len(u.Args) == 0 || u.Args[0] != x || hasValue(u.Args[1:], x) {
				return false
			}
			switch u.Op {
			case ir.OpLoad, ir.OpFieldLoad, ir.OpIndexLoad:
			case ir.OpStore, ir.OpFieldStore, ir.OpIndexStore:
				if !stores {
					return false
				}
			case ir.OpAddrOf:
				if u.IR == nil || u.IR.Global != "" {
					return false
				}
				work = append(work, u.Dsts...)
			default:
				return false
			}
		}
	}
	return true
}

// unseenAtCall filters out of the elements found for a captured cell (read by a closure that is called by the call
// instruction r) those that the call cannot see: the same rule as for a load (readOf). One that is seen only where
// something panics is marked (found.IfPanics).
func (s *state) unseenAtCall(fs []found, r *sg.Instr) []found {
	o := s.order
	if o == nil || r == nil {
		return fs
	}
	saved := o.readAt
	o.readAt = r
	defer func() { o.readAt = saved }()
	var out []found
	for i, f := range fs {
		read := s.readOf(f, f.Cell.Path)
		if read != readSeen && out == nil {
			out = append(make([]found, 0, len(fs)), fs[:i]...)
		}
		if out != nil && read != readNever {
			f.IfPanics = read == readIfPanics
			out = append(out, f)
		}
	}
	if out == nil {
		return fs
	}
	return out
}
