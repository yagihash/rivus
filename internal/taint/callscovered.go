package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// closureCalls says how the calls of function values that may reach a closure are bound: calls is how many there are,
// and bound is the make_closure instructions (their captured values) that all of them were bound to; unbound is true
// when one of them has no binding for it, or has another one.
type closureCalls struct {
	calls   int
	bound   []*sg.Value
	unbound bool
}

// closureCallIndex finds, in the form of the program alone (nothing that depends on the order of the analysis), the
// calls of function values that have the closure as a candidate.
func (e *Engine) closureCallIndex() map[ir.FuncID]*closureCalls {
	e.boundOnce.Do(func() {
		e.boundCalls = map[ir.FuncID]*closureCalls{}
		for _, fn := range e.prog.Funcs {
			for _, b := range fn.Blocks {
				for _, in := range b.Instrs {
					if in.Op != ir.OpCall || in.Callee == nil || in.Callee.Kind != ir.CalleeValue {
						continue
					}
					for _, c := range in.Callee.ValueCands {
						cc := e.boundCalls[c.ID]
						if cc == nil {
							cc = &closureCalls{}
							e.boundCalls[c.ID] = cc
						}
						cc.calls++
						f := e.prog.ByID[string(c.ID)]
						args, ok := in.CandidateBindings[f]
						if !ok && in.Static == f && len(in.Bindings) > 0 {
							args, ok = in.Bindings, true // the closure that is called right where it is made
						}
						if !ok || len(args) == 0 {
							cc.unbound = true
							continue
						}
						if len(cc.bound) > 0 && !sameValues(cc.bound, args) {
							cc.unbound = true
						}
						cc.bound = args
					}
				}
			}
		}
	})
	return e.boundCalls
}

func sameValues(a, b []*sg.Value) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// coveredByCalls reports whether the closure made here is called only by calls that bind what it captured to the values
// of this make_closure, and is used in no other way than by such calls: the call applies its summary with its captured
// values bound, and applying it where it is made as well would count it twice (assumed_call is for what is not seen). The
// decision is by the form of the program (the candidates of the calls and the uses of the closure), not by what the
// analysis has found, so it does not depend on the order.
//
// The closure may be copied, chosen by a φ, called right here, stored (a variable, a field, an element) or sent or
// appended; given to a function, returned, captured by another closure or written to a global it is not covered (a call
// of another function may call it). At least one call must reach it.
func (s *state) coveredByCalls(mk *sg.Instr, fn *sg.Func) bool {
	if len(mk.Dsts) != 1 {
		return false
	}
	cc := s.eng.closureCallIndex()[ir.FuncID(fn.ID)]
	if cc == nil || cc.unbound || cc.calls == 0 || !sameValues(cc.bound, mk.Args) {
		return false
	}
	useIndex := s.uses()
	seen := map[*sg.Value]bool{}
	work := []*sg.Value{mk.Dsts[0]}
	for len(work) > 0 {
		x := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[x] {
			continue
		}
		seen[x] = true
		for _, u := range useIndex[x] {
			switch {
			case u.Op == ir.OpCall && u.Callee != nil && u.Callee.Kind == ir.CalleeValue && len(u.Args) > 0 && u.Args[0] == x && !hasValue(u.Args[1:], x):
				// called right here
			case u.Op == sg.OpPhi, u.Op == ir.OpCopy && u.IR != nil && !u.IR.View && len(u.Args) == 1:
				work = append(work, u.Dsts...)
			case u.Op == ir.OpStore, u.Op == ir.OpFieldStore, u.Op == ir.OpIndexStore:
				// kept in a variable, a field or an element: it is read by the calls that the program has
			case u.Op == ir.OpCall && u.Callee != nil && u.Callee.Kind == ir.CalleeStatic && (u.Callee.Symbol == "chan.send" || u.Callee.Symbol == "builtin.append"):
			default:
				return false
			}
		}
	}
	return true
}
