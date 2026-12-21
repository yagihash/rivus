package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The assumed_call of a closure that is passed to the functions of the project which call it (capcells.go).
//
// A closure that is passed as an argument to a function of the project, which calls it (apply(f)) or passes it on to
// another one that does (twice(f), the body of a range over a function), is called with what it captured: the closure
// value carries it, and the call binds it there. Applying it where it is made as well (assumed_call) counts it twice.
// coveredByCarried says when it is so, by the form of the program (not by what the analysis found, so that it does not
// depend on the order) and, for one condition, by whether a summary is complete (summaryMayMiss, below): every use of the closure is a call of it here, a copy or a φ, or an argument of a call of a
// function of the project whose parameter is only called or passed on in the same way; and every call of a function
// value that has the closure as a candidate is one of those calls (or binds the closure where it is made). A closure that
// is returned, stored, put in a container (coveredByCalls), given to a dependency or a function without a body, keeps its
// assumed_call.
//
// The calls that bind it are in the functions it is passed to: their summaries carry the flow. A function whose analysis
// was stopped (the budget, a time limit) or did not reach a fixed point may have no summary of that call, and the flow
// would be lost with no word of it at the closure: the closure made here keeps its assumed_call then (summaryMayMiss).
// That is not the form of the program, but it only grows (a function once stopped is not analysed again).
//
// Known gap (not fixed; review of #975): when the function that makes the closure and the function it is passed to are in
// one SCC of the call graph, the callee may get degraded after the caller was analysed. The caller is analysed again only
// when the Sig of a summary it uses changes; a degraded mark that leaves the Sig as it is does not, so the caller keeps
// the answer "covered" it had, and its assumed_call stays off. The flow that the stopped callee's summary lacks is then
// missed at the closure with no note at the closure (the callee itself is noted as degraded). The case needs a closure
// passed around inside a recursive cycle whose analysis hits a limit; rivus-bench has none.

// paramReach is what a value passed at a parameter reaches: the calls of function values that call it, and ok when every
// use of it is one that coveredByCarried accepts.
type paramReach struct {
	calls []*sg.Instr
	// through is the functions the value is passed to (g and the ones it passes it on to): their summaries hold the calls.
	through []*sg.Func
	ok      bool
}

type paramKey struct {
	fn  *sg.Func
	idx int
}

// maxCarryDepth bounds how far a parameter is followed into the functions it is passed on to.
const maxCarryDepth = 8

// coveredByCarried reports whether every call that may reach the closure made here is one that the closure is passed
// to (through the parameters of functions of the project), and none is out of sight. reached are the calls the closure is
// passed to (appliedby.go records them).
func (s *state) coveredByCarried(mk *sg.Instr, fn *sg.Func) (map[*sg.Instr]bool, bool) {
	if !s.capCellsOn() || len(mk.Dsts) != 1 {
		return nil, false
	}
	idx := s.eng.closureCallIndex()[ir.FuncID(fn.ID)]
	if idx == nil || idx.calls == 0 {
		return nil, false
	}
	var through []*sg.Func
	reached, passed, ok := valueReach(s.uses(), mk.Dsts[0], func(g *sg.Func, j int) paramReach {
		r := s.eng.paramReach(g, j, 0, map[paramKey]bool{})
		through = append(through, r.through...)
		return r
	})
	if !ok || !passed {
		return nil, false // not passed to a function: coveredByCalls says
	}
	for _, g := range through {
		if s.eng.summaryMayMiss(g) {
			return nil, false // the call of the closure may be missing from its summary
		}
	}
	for site, bound := range idx.sites {
		if reached[site] {
			continue
		}
		if bound != nil && sameValues(bound, mk.Args) {
			continue
		}
		return nil, false // a call that may reach the closure and that is not given it from here
	}
	for c := range reached {
		if c.Callee.ValueLimit != "" || !hasValueCand(c, fn.ID) {
			return nil, false // a call that does not follow the closure
		}
	}
	return reached, true
}

func hasValueCand(c *sg.Instr, id string) bool {
	for _, v := range c.Callee.ValueCands {
		if string(v.ID) == id {
			return true
		}
	}
	return false
}

// valueReach follows the uses of the function value v: the calls of it (reached), the copies and φ, and the calls of
// functions of the project that it is passed to (passed; what the parameter reaches is param's). ok is false at any other
// use.
func valueReach(useIndex map[*sg.Value][]*sg.Instr, v *sg.Value, param func(g *sg.Func, j int) paramReach) (reached map[*sg.Instr]bool, passed, ok bool) {
	reached = map[*sg.Instr]bool{}
	seen := map[*sg.Value]bool{}
	work := []*sg.Value{v}
	for len(work) > 0 {
		x := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[x] {
			continue
		}
		seen[x] = true
		for _, u := range useIndex[x] {
			n := len(u.Args)
			switch {
			case u.Op == ir.OpCall && u.Callee != nil && u.Callee.Kind == ir.CalleeValue && n > 0 && u.Args[0] == x && !hasValue(u.Args[1:], x):
				reached[u] = true
			case u.Op == sg.OpPhi, u.Op == ir.OpCopy && u.IR != nil && !u.IR.View && n == 1:
				work = append(work, u.Dsts...)
			case u.Op == ir.OpCall && u.Callee != nil && u.Callee.Kind == ir.CalleeStatic && u.Static != nil && !u.Static.Dep &&
				n == len(u.Static.Params) && len(u.Static.FreeVars) == 0:
				j := -1
				for i, a := range u.Args {
					if a == x {
						if j >= 0 {
							return nil, false, false // passed twice
						}
						j = i
					}
				}
				r := param(u.Static, j)
				if !r.ok {
					return nil, false, false
				}
				for _, c := range r.calls {
					reached[c] = true
				}
				passed = true
			default:
				return nil, false, false
			}
		}
	}
	return reached, passed, true
}

// paramReach is valueReach of the parameter j of g, remembered: it depends on the form of the program only. A function
// that passes it back to itself (a cycle) or too far is not followed (not ok).
func (e *Engine) paramReach(g *sg.Func, j, depth int, onPath map[paramKey]bool) paramReach {
	k := paramKey{g, j}
	if v, ok := e.paramCalls.Load(k); ok {
		return v.(paramReach)
	}
	if onPath[k] || depth > maxCarryDepth || g.Dep || j < 0 || j >= len(g.Params) {
		return paramReach{}
	}
	onPath[k] = true
	defer delete(onPath, k)
	useIndex := map[*sg.Value][]*sg.Instr{}
	for _, blk := range g.Blocks {
		for _, in := range blk.Instrs {
			for _, a := range in.Args {
				if a != nil {
					useIndex[a] = append(useIndex[a], in)
				}
			}
		}
	}
	cut := false
	through := []*sg.Func{g}
	reached, _, ok := valueReach(useIndex, g.Params[j], func(h *sg.Func, i int) paramReach {
		r := e.paramReach(h, i, depth+1, onPath)
		if !r.ok {
			cut = true
		}
		through = append(through, r.through...)
		return r
	})
	r := paramReach{ok: ok, through: through}
	for c := range reached {
		r.calls = append(r.calls, c)
	}
	if ok || !cut {
		// a result that a cycle or the depth made not ok is not kept: from another start it may be ok
		e.paramCalls.Store(k, r)
	}
	return r
}

// summaryMayMiss reports whether the summary of fn may miss flows: its analysis was stopped by a limit (degraded) or did
// not reach a fixed point (notConverged). Both only grow while the run goes on.
func (e *Engine) summaryMayMiss(fn *sg.Func) bool {
	id := e.funcID(fn)
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.degraded[fn] != 0 || e.notConvergedSet[id]
}
