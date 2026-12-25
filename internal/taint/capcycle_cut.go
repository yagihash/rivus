package taint

import (
	"sort"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// In a function of a Dart dependency that is in a recursion (inNamedCycle), a call of a function value is not given what
// the called closure captured (capBindings): every turn of the recursion binds it again on top of what it bound before,
// and the summaries of adapters that wrap one another through an interface grew without end. The flows that go through
// those values are not followed, and capCutRecords says so.
//
// Which calls these are is read from the form of the program alone, so the answer does not depend on the order of the work.

// cutsCaptures reports whether the calls of function values in this function are not given what the closures captured.
func (s *state) cutsCaptures() bool {
	return !s.eng.prog.HasEnv && s.fn.Dep && ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart && s.eng.inNamedCycle(s.fn)
}

// noteCutCapture keeps the closure fn, whose captured values a call did not get although the summary of fn depends on
// them. It is kept by the engine: the notes of a function of a dependency are not written.
func (s *state) noteCutCapture(fn *sg.Func) { s.eng.cutCaptures.Store(fn, true) }

// capCutRecords is one capture_unbound note for each closure that noteCutCapture kept, at the place that makes it.
func (e *Engine) capCutRecords() []*Uncertainty {
	var fns []*sg.Func
	e.cutCaptures.Range(func(k, _ any) bool {
		fns = append(fns, k.(*sg.Func))
		return true
	})
	sort.Slice(fns, func(i, j int) bool { return fns[i].ID < fns[j].ID })
	var out []*Uncertainty
	for _, fn := range fns {
		mk, ok := e.closureMakers()[fn.ID]
		if !ok {
			continue
		}
		u := newUncertainty(KindDepthLimit, "capture_unbound: the closure made here captured "+itoa(len(fn.FreeVars))+
			" value(s), and a call of it in a function of a recursion of a Dart dependency is not given them: the flows that go through them are not followed", e.funcID(fn))
		u.Func = e.funcID(mk.fn)
		u.pos = mk.pos
		e.fill(u)
		out = append(out, u)
	}
	return out
}
