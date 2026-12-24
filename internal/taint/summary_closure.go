package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// closureSite is the function that makes a closure, and the place where it does.
type closureSite struct {
	fn  *sg.Func
	pos ir.Pos
}

// closureMakers is where each closure is made, by the ID of the closure.
func (e *Engine) closureMakers() map[string]closureSite {
	e.makersOnce.Do(func() {
		e.makers = map[string]closureSite{}
		for _, f := range e.prog.Funcs {
			for _, b := range f.Blocks {
				for _, in := range b.Instrs {
					if in.Op == ir.OpMakeClosure && in.IR != nil && in.IR.Func != "" {
						if _, ok := e.makers[string(in.IR.Func)]; !ok {
							e.makers[string(in.IR.Func)] = closureSite{f, in.Pos}
						}
					}
				}
			}
		}
	})
	return e.makers
}

// noteUnboundCapture records that a closure is called without the values it captured: the
// function that made it knows them, the call in the helper does not. The uncertainty is at the
// place where the closure is made (the function that holds the values, which is where a reader of
// a lost flow looks), of kind depth_limit (rivus' limit: the summary of the helper does not carry
// the captured values of the closure it is given), and it changes nothing of what is found.
func (s *state) noteUnboundCapture(cc *callCtx, fn *sg.Func) {
	s.noteUnbound(cc, fn, "a function it was handed to calls it without them (they are known only here)")
}

// noteUnboundCell is noteUnboundCapture for a call whose called value holds none of the values that the closure captured
// in its cell (capcells.go): it came through a place that does not carry them.
func (s *state) noteUnboundCell(cc *callCtx, fn *sg.Func) {
	s.noteUnbound(cc, fn, "a call of it has no binding of them in the cell of the value it calls (the value came through a place that does not carry them: a dependency, a global, an interface, reflection)")
}

// noteUncarried is noteUnboundCapture for a call whose called value carries only some of the values that the closure
// captured (capreturned.go).
func (s *state) noteUncarried(cc *callCtx, fn *sg.Func) {
	s.noteUnbound(cc, fn, "the value that a dependency returns carries only those that come from a parameter of the function that made it, and a call of it depends on another")
}

func (s *state) noteUnbound(cc *callCtx, fn *sg.Func, why string) {
	id := s.eng.funcID(fn)
	u := newUncertainty(KindDepthLimit, "capture_unbound: the closure made here captured "+itoa(len(fn.FreeVars))+
		" value(s), and "+why+": the flows that go through them are not followed", id)
	u.Func = id
	u.pos = cc.in.Pos
	if mk, ok := s.eng.closureMakers()[fn.ID]; ok {
		u.Func, u.pos = s.eng.funcID(mk.fn), mk.pos
	}
	if !s.inDep() {
		s.uncertain = append(s.uncertain, u)
	}
	if cc.in.Callee != nil {
		for _, c := range cc.in.Callee.ValueCands {
			if c.Returned && string(c.ID) == fn.ID {
				// the closure came back from a called function: the call is where a reader of a lost flow looks
				s.newNote(cc.in, KindDepthLimit, "capture_unbound: the closure that this call got back from a function captured "+itoa(len(fn.FreeVars))+
					" value(s), and they are known only where it was made: the call is followed, the flows that go through them are not", id)
				break
			}
		}
	}
}

// usesCaptures reports whether what the summary says depends on the values the function captured
// (the parameters after the declared ones), or writes to one of them: only then does not knowing
// them lose anything. It is asked at every application of the summary, so the answer for every number of
// declared parameters (the highest parameter that the summary names) is made once.
func (e *Engine) usesCaptures(sum *Summary, declared int) bool {
	sum.paramsOnce.Do(func() {
		n := 0
		sum.highestParam, n = highestParam(sum)
		e.captureScanElems.Add(int64(n))
	})
	return sum.highestParam >= declared
}

// highestParam is the highest parameter that the summary writes to or takes a value of (-1: none), and how many of its
// outputs, elements and sinks were gone over to find it.
func highestParam(sum *Summary) (highest, scanned int) {
	highest, scanned = -1, len(sum.Outputs)+len(sum.Sinks)
	for _, o := range sum.Outputs {
		if o.Kind == OutParam {
			highest = max(highest, o.Index)
		}
		scanned += len(o.Elems)
		for _, oe := range o.Elems {
			if oe.E.Kind == Param {
				highest = max(highest, int(oe.E.Param))
			}
		}
	}
	for _, sk := range sum.Sinks {
		if sk.Elem.Kind == Param {
			highest = max(highest, int(sk.Elem.Param))
		}
	}
	return highest, scanned
}
