package taint

// Whether what a parameter or captured variable of a function holds can reach a call (decidesCalls), which says
// whether its origin is worth giving to the function (originSeeds).
//
// The question is one of reachability in a graph: a node is a parameter or captured variable of a function (a slot), an
// edge goes to the slot that the value is handed on to, and the answer is yes when a slot that makes a call of the value
// can be reached. The slots of a cycle reach each other and so have one answer, which is kept only when the whole cycle
// has been looked at: an answer found on the way round a cycle would depend on where the walk started (Tarjan's
// algorithm). Every slot is read once, so a long chain of calls costs as much as its length.

import (
	"sync"
	"sync/atomic"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

type originSlot struct {
	fn *sg.Func
	i  int
}

// originMemo keeps what decidesCalls found.
type originMemo struct {
	m sync.Map // originSlot -> bool, the final answers only
	// scanned counts the instructions read to find them
	scanned atomic.Int64
}

// decidesCalls says whether what the parameter or captured variable i of fn holds can reach a call that fn makes: it is
// called, or passed to a function where it can.
func (e *Engine) decidesCalls(fn *sg.Func, i int) bool {
	root := originSlot{fn, i}
	if v, ok := e.originUse.m.Load(root); ok {
		return v.(bool)
	}
	// Each call has a walk of its own: two that meet find the same answers.
	index := map[originSlot]int{} // the slots read by this walk that have no answer yet
	var stack []originSlot
	// visit returns the lowest index on the stack that k reaches, and whether a call can be reached from k.
	var visit func(k originSlot) (int, bool)
	visit = func(k originSlot) (int, bool) {
		n := len(stack)
		index[k], stack = n, append(stack, k)
		called, next := e.slotUse(k)
		low := n
		for _, w := range next {
			if called {
				break
			}
			if v, ok := e.originUse.m.Load(w); ok {
				called = v.(bool)
			} else if at, ok := index[w]; ok {
				low = min(low, at)
			} else {
				var at int
				at, called = visit(w)
				low = min(low, at)
			}
		}
		// Every slot on the stack reaches one that the walk is on the way of, and so k: when k reaches a call, all of them do.
		// Otherwise the answer is final for the slots of a cycle only when the walk leaves the first of them.
		if called || low == n {
			from := n
			if called {
				from = 0
			}
			for _, s := range stack[from:] {
				e.originUse.m.Store(s, called)
				delete(index, s)
			}
			stack = stack[:from]
		}
		return low, called
	}
	_, got := visit(root)
	return got
}

// slotUse reads the function of the slot: whether it makes a call of what the slot holds, and else the slots that it
// hands it on to.
func (e *Engine) slotUse(k originSlot) (called bool, next []originSlot) {
	fn := k.fn
	var start *sg.Value
	if k.i < len(fn.Params) {
		start = fn.Params[k.i]
	} else if j := k.i - len(fn.Params); j < len(fn.FreeVars) {
		start = fn.FreeVars[j]
	}
	if start == nil {
		return false, nil
	}
	seen := map[*sg.Value]bool{}
	work := []*sg.Value{start}
	for len(work) > 0 {
		x := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[x] {
			continue
		}
		seen[x] = true
		for _, b := range fn.Blocks {
			e.originUse.scanned.Add(int64(len(b.Instrs)))
			for _, in := range b.Instrs {
				for pos, a := range in.Args {
					if a != x {
						continue
					}
					switch {
					case in.Op == ir.OpCall && in.Callee != nil:
						switch {
						case in.Callee.Kind == ir.CalleeStatic && in.Static != nil:
							if !in.Static.Dep {
								next = append(next, originSlot{in.Static, pos})
							}
						default:
							return true, nil
						}
					case in.Op == ir.OpStore && pos == 1:
						work = append(work, in.Args[0])
					case in.Op == ir.OpMakeClosure && in.IR != nil:
						f := e.prog.ByID[string(in.IR.Func)]
						if f != nil && usedByCall(fn, in.Dsts) {
							next = append(next, originSlot{f, len(f.Params) + pos})
						}
					case in.Op == ir.OpLoad || in.Op == ir.OpCopy || in.Op == ir.OpConvert || in.Op == sg.OpPhi:
						work = append(work, in.Dsts...)
					}
				}
			}
		}
	}
	return false, next
}
