package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// inNamedCycle reports whether fn, or a function that fn is a closure of, is in a cycle of the calls that name their
// function (static or virtual) and of the closures each function makes: a recursion, in itself or through its closures
// (capCarried). The calls of function values are left out, unlike in the order of the analysis: a function that calls
// what it is given (run(() => f())) would be in a cycle with every closure given to it, and no wrapper would carry
// anything.
func (e *Engine) inNamedCycle(fn *sg.Func) bool {
	e.namedCyclesOnce.Do(func() {
		callees := func(in *sg.Instr) []*sg.Func {
			if in.Op == ir.OpMakeClosure && in.IR != nil {
				if f := e.prog.ByID[string(in.IR.Func)]; f != nil {
					return []*sg.Func{f}
				}
			}
			return namedCallees(in)
		}
		sccs, _ := order(e.prog.Funcs, callees)
		e.namedCycles = recursiveFuncs(sccs, callees)
	})
	makers := e.closureMakers()
	for seen := map[*sg.Func]bool{}; fn != nil && !seen[fn]; fn = makers[fn.ID].fn {
		if e.namedCycles[fn] != 0 {
			return true
		}
		seen[fn] = true
	}
	return false
}

// namedCallees are the functions with a body that a call which names its function (static or virtual) may reach; nil for
// any other instruction, a call of a function value included.
func namedCallees(in *sg.Instr) []*sg.Func {
	if in.Op != ir.OpCall || in.Callee == nil || in.Callee.Kind == ir.CalleeValue {
		return nil
	}
	if in.StaticID == "" {
		return in.CandidateFns
	}
	if in.Static != nil {
		return []*sg.Func{in.Static}
	}
	return nil
}
