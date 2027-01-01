package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// ref names an element in a cell.
type ref struct {
	Loc Loc
	E   Elem
}

// whyRef is a why and the reference it holds, made in one piece (one
// allocation for the two, which are made millions of times).
type whyRef struct {
	w why
	r ref
}

// newWhyFrom makes a why that came from the element e of the location l.
func newWhyFrom(fn *sg.Func, desc string, l Loc, e Elem) *why {
	x := &whyRef{}
	x.r = ref{l, e}
	x.w = why{fn: fn, desc: desc, from: &x.r}
	return &x.w
}

// why records how an element first got into a cell, so that a path from a
// source to a sink can be reconstructed.
type why struct {
	fn   *sg.Func
	pos  cpos
	desc string
	// flat: the hop is the application of a result or a parameter output of a summary that did not keep the shape of what it read (OutElem.KeepShape):
	// what the element is at is not where the caller's cells had it (flatCauseOf)
	flat  flatCause
	kind  stepKind // what the step of this hop is (stepsOf)
	kept  bool     // a cell has this reason, or a copy of it (keepHop)
	mark  flowMark // the mark with which the element arrives (flowmark.go)
	from  *ref
	steps *rope // steps taken inside a callee, spliced in from its summary
	// rare holds what few hops have (the notes, the model, the guards): a hop
	// is made millions of times, and a plain one is a good deal smaller
	// without them. It is nil when none of them is set, which reads the same as
	// all of them being empty.
	rare *whyRare
}

// whyRare is what only some hops have.
type whyRare struct {
	notes []*Uncertainty
	model *ModelRef
	// keepsShape: the model of this hop moved what it read to the same places below its destination (a flow with same_shape):
	// the hop is a plain copy for flatCauseOf, not the collection into one cell that a model is. A hop without a model has it
	// when it is a capture by a closure that only reads fields of what it captured or hands it to calls that do no more (capfields.go), or the copy of unmodeledKeepPath
	keepsShape bool
	// aliasTold: the pointer_alias note of this hop only tells the reader of a path, and flatCauseOf does not read it
	// (withToldAliasNote)
	aliasTold bool
	// guards are the parameter dependent conditions under which this hop
	// happens. They are recorded where flows meet or leave: at a phi, a
	// return and a sink. unguarded is set when the same element also gets
	// here without them, so that the guards no longer describe it.
	guards    []Guard
	unguarded bool
	// calleeGuards are the guards of a summary applied here, in the callee's
	// terms; call tells how to read them from this side.
	calleeGuards []Guard
	call         *callInfo
	// shared: the hops of one call hold this one value (the notes of the call are
	// all they have). A hop that changes it makes its own first (mk).
	shared bool
	// lead: the steps of the function that wrote the global variable that the callee of this hop read; they come before the call
	// (OutElem.Lead), which stepsOf puts in front
	lead *rope
}

func (w *why) notes() []*Uncertainty {
	if w.rare == nil {
		return nil
	}
	return w.rare.notes
}

func (w *why) model() *ModelRef {
	if w.rare == nil {
		return nil
	}
	return w.rare.model
}

func (w *why) guards() []Guard {
	if w.rare == nil {
		return nil
	}
	return w.rare.guards
}

// isParamSeed reports whether the hop is the seed of a `kind: param` source (put
// into the cell of the parameter by seedParam), not something the function did.
func (w *why) isParamSeed() bool {
	return w != nil && w.from == nil && strings.HasPrefix(w.desc, "source: parameter ")
}

// setLead puts the steps of the writer of a global variable before the call of the hop (nil: none).
func (w *why) setLead(lead *rope) {
	if lead != nil {
		w.mk().lead = lead
	}
}

func (w *why) unguarded() bool { return w.rare != nil && w.rare.unguarded }

func (w *why) calleeGuards() []Guard {
	if w.rare == nil {
		return nil
	}
	return w.rare.calleeGuards
}

func (w *why) call() *callInfo {
	if w.rare == nil {
		return nil
	}
	return w.rare.call
}

// plain reports whether the hop has no guards and no summary applied.
func (w *why) plain() bool {
	return w.rare == nil || (len(w.rare.guards) == 0 && len(w.rare.calleeGuards) == 0 && w.rare.call == nil)
}

func (w *why) mk() *whyRare {
	if w.rare == nil {
		w.rare = &whyRare{}
	} else if w.rare.shared {
		w.rare = w.copyRare()
	}
	return w.rare
}

// copyRare is a copy of what the hop has that few hops have, for the one that changes it. It is nil when there is none.
func (w *why) copyRare() *whyRare {
	if w.rare == nil {
		return nil
	}
	r := *w.rare
	r.shared = false
	return &r
}

func (w *why) setNotes(n []*Uncertainty) {
	if n == nil && w.rare == nil {
		return
	}
	w.mk().notes = n
}

func (w *why) setModel(m *ModelRef) {
	if m != nil {
		w.mk().model = m
	}
}

// setKeepsShape marks the hop of a model flow that kept the shape of what it moved (Flow.SameShape).
func (w *why) setKeepsShape() { w.mk().keepsShape = true }

func (w *why) setGuards(g []Guard) {
	if g == nil && w.rare == nil {
		return
	}
	w.mk().guards = g
}

func (w *why) setCallee(g []Guard, c *callInfo) {
	if g == nil && c == nil && w.rare == nil {
		return
	}
	r := w.mk()
	r.calleeGuards, r.call = g, c
}

func (w *why) markUnguarded() { w.mk().unguarded = true }

// whyOf returns the reason the element got into the cell, if the analysis
// of the function put it there.
func (s *state) whyOf(r ref) *why {
	cm := s.cells[r.Loc.Root]
	if cm == nil {
		return nil
	}
	set := cm[r.Loc.Path]
	if set == nil {
		return nil
	}
	return set[r.E]
}

func (s *state) whyFn(in *sg.Instr, kind string) func(f found) *why {
	return func(f found) *why {
		w := newWhyFrom(s.fn, kind, f.Cell, f.Orig)
		w.mark = s.markOf(f)
		if in != nil {
			w.pos = packPos(in.Pos)
		}
		if f.Cut {
			w = s.withCutNote(w, f.Cell.Root, f.E.Path(), -1, "read")
		}
		return w
	}
}

// whyCall is whyFn for the hop of a call of sym that the program does not read the body of (a model, or a function value that
// stands for one): it is a call, as the hops of applySummary are.
func (s *state) whyCall(in *sg.Instr, sym string) func(f found) *why {
	base := s.whyFn(in, "call "+sym)
	return func(f found) *why {
		w := base(f)
		w.kind = stepCall
		return w
	}
}

// whyGuarded is whyFn with guards.
func (s *state) whyGuarded(in *sg.Instr, kind string, gs []Guard) func(f found) *why {
	base := s.whyFn(in, kind)
	return func(f found) *why {
		w := base(f)
		w.setGuards(gs)
		s.guarded = s.guarded || len(gs) > 0
		return w
	}
}

func (s *state) whyNote(in *sg.Instr, kind string, u *Uncertainty) func(f found) *why {
	base := s.whyFn(in, kind)
	return func(f found) *why {
		w := base(f)
		w.setNotes(appendNote(w.notes(), u))
		return w
	}
}

// origin is the reason for an element that appears out of nothing (a source
// or a parameter).
func (s *state) origin(pos ir.Pos, kind string) *why {
	return &why{fn: s.fn, pos: packPos(pos), desc: kind}
}

func (s *state) stepsOf(w *why) *rope {
	var out *rope
	if w.desc != "" && !skipStep(w.desc) {
		rec := newRec(s.eng.funcID(w.fn), w.desc, w.pos, w.model(), w.notes())
		rec.kind = w.kind
		out = leaf(rec)
	} else if len(w.notes()) > 0 {
		out = leaf(newRec(s.eng.funcID(w.fn), w.desc, w.pos, nil, w.notes()))
	}
	if out != nil && w.flat != flatNone && s.eng.opts.PassStats {
		if out.s.rare == nil {
			out.s.rare = &stepRare{}
		}
		out.s.rare.flat = w.flat
	}
	out = cat(out, w.steps)
	if w.rare != nil && w.rare.lead != nil {
		out = cat(w.rare.lead, out)
	}
	return out
}

// skipStep hides bookkeeping hops that carry no information for a reader.
func skipStep(desc string) bool {
	switch desc {
	case "phi", "convert", "alias", "param":
		return true
	}
	return false
}
