package taint

import (
	"fmt"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A variable that a closure captures is a cell that keeps its address (cellorder.go) when the closure only reads it and is
// only called where it is made:
//
//   - the closure reads the captured variable (a load, a field load, an index load, an address derived from it) and does not
//     write it, give it to a call, store it, return it or capture it again: the cell is not written but where this function
//     writes it;
//   - every use of the closure value is a call of it, right here and not in a goroutine (a defer makes an edge that turns the
//     order off altogether): the closure reads the cell where that call is, and nowhere else.
//
// The call is then the read of the cell: `x := source(); f := func() int { return x }; x = 20; r := f()` does not see the
// source, for the store of 20 runs before the call on every way to it (strong.go). The decision is made from the
// instructions alone, so it is the same in every pass and every run.

// closureKeepsCell reports whether the make_closure instruction u, which binds the address x of a variable, leaves the cell
// of x in order: see above.
func (s *state) closureKeepsCell(u *sg.Instr, x *sg.Value) bool {
	if u.IR == nil || u.IR.Func == "" || len(u.Dsts) != 1 {
		return false
	}
	fn := s.eng.prog.ByID[string(u.IR.Func)]
	if fn == nil || len(u.Args) != len(fn.FreeVars) {
		return false
	}
	for i, a := range u.Args {
		if a == x && !onlyLoaded(fn, fn.FreeVars[i]) {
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
func onlyLoaded(fn *sg.Func, fv *sg.Value) bool {
	use := map[*sg.Value][]*sg.Instr{}
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			for _, a := range in.Args {
				if a != nil {
					use[a] = append(use[a], in)
				}
			}
		}
	}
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
// instruction r) those that the call cannot see: the same rule as for a load (unseenAtRead).
func (s *state) unseenAtCall(fs []found, r *sg.Instr) []found {
	o := s.order
	if o == nil || r == nil {
		return fs
	}
	saved := o.readAt
	o.readAt = r
	if strings.HasSuffix(s.fn.ID, "::assigned_after_poll") && len(fs) > 0 {
		msg := fmt.Sprintf("DBGU call=%s@b%d.%d ncells=%d\n", r.Callee.Func, r.Block.Index, r.Index, len(o.cells))
		for _, f := range fs {
			c := o.cells[f.Cell.Root]
			msg += fmt.Sprintf("  found root=%v path=%q orig=%v ordered=%v", f.Cell.Root, f.Cell.Path, f.Orig, c != nil)
			if c != nil {
				w := c.elems[elemKey{f.Cell.Path, f.Orig}]
				msg += fmt.Sprintf(" any=%v nelems=%d w=%v", c.any, len(c.elems), w != nil)
				if w != nil {
					msg += fmt.Sprintf(" wany=%v", w.any)
					for in := range w.by {
						msg += fmt.Sprintf(" [%v@b%d.%d before=%v]", in.Op, in.Block.Index, in.Index, s.canRunBefore(in, r))
					}
				}
			}
			msg += "\n"
		}
		dbgBuf += msg
		if strings.HasSuffix(string(r.Callee.Func), "::block_on") {
			panic(dbgBuf)
		}
	}
	defer func() { o.readAt = saved }()
	var out []found
	for i, f := range fs {
		if s.unseenAtRead(f) {
			if out == nil {
				out = append(make([]found, 0, len(fs)), fs[:i]...)
			}
			continue
		}
		if out != nil {
			out = append(out, f)
		}
	}
	if out == nil {
		return fs
	}
	return out
}

var dbgBuf string
