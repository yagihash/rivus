package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/sg"
)

// A path through the values that closures captured (/cap:, capcells.go) that is cut at the depth does not stand for them:
// what a closure captured is read only through its own step, so a cut above that step loses the flows through the values,
// where a cut of fields adds them. Each function with such a cut has a note.

// dropsCapStep reports whether the cut of p to kept dropped a step of a captured value. The cut before a closure comes
// back (capRepeatCut) is not one: what is below it is the loop of the closures that the path already went through.
func dropsCapStep(p, kept string) bool {
	if c, ok := capRepeatCut(p); ok {
		p = c
	}
	return len(p) > len(kept) && strings.Contains(p[len(kept):], "/cap:")
}

func (e *Engine) noteCapDepthCut(fn *sg.Func) {
	e.mu.Lock()
	e.capDepthCut[fn] = true
	e.mu.Unlock()
}

// capDepthCutRecords is one capture_unbound note for each function that noteCapDepthCut kept, at the function.
func (e *Engine) capDepthCutRecords() []*Uncertainty {
	fns := make([]*sg.Func, 0, len(e.capDepthCut))
	for fn := range e.capDepthCut {
		fns = append(fns, fn)
	}
	slices.SortFunc(fns, func(a, b *sg.Func) int { return strings.Compare(a.ID, b.ID) })
	var out []*Uncertainty
	for _, fn := range fns {
		u := newUncertainty(KindDepthLimit, "capture_unbound: an access path through a value that a closure captured was cut at the depth of this function (-k): "+
			"the flows that go through what is below the cut may not be followed", e.funcID(fn))
		u.Func = e.funcID(fn)
		u.pos = fn.Pos
		e.fill(u)
		out = append(out, u)
	}
	return out
}
