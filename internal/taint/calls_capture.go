package taint

import (
	"fmt"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// noteDepBodies records, for a call of a modelled interface method, the candidates whose body is in the
// program but belongs to a dependency: they are not read (the model stands for them), and a dynamic_dispatch
// cannot tell that from a candidate that was never there (dependency_body_unread).
func (s *state) noteDepBodies(ci *sg.Instr, cc *callCtx, fns []callee) {
	var ids []string
	for _, c := range fns {
		if c.fn != nil && c.fn.Dep {
			ids = append(ids, c.id)
		}
	}
	if len(ids) == 0 {
		return
	}
	sort.Strings(ids)
	n := s.newNote(ci, KindDependencyBodyUnread, fmt.Sprintf("%d candidate(s) of %s have a body in a dependency that is not read (the model stands for them): what they hand on to an implementation of the project is not followed (rivus' limit)", len(ids), cc.sym), cc.sym)
	n.Candidates = ids
}

// staticImplOfModelledTrait: a call that the compiler resolved (Rust: the type is known, the call is of the impl
// `<A as std::io::Write>::write`) and that the extractor names by the trait's method, which has a model. It is the
// same method as the dynamic call of the trait, with the impl known: the model says what the implementations outside
// the code do, and the impl of the project is read besides (the sum, as for a dynamic call).
func staticImplOfModelledTrait(ci *sg.Instr) bool {
	if ci.Callee == nil || ci.Callee.Kind != ir.CalleeStatic || ci.Static == nil || ci.Static.Dep {
		return false
	}
	id := string(ci.StaticID)
	return strings.HasPrefix(id, "<") && strings.Contains(id, " as ") && id != ci.Callee.Symbol
}

// hasOwnBody reports whether one of the callees is code of the project (not of a
// dependency) that the program has.
func hasOwnBody(fns []callee) bool {
	for _, c := range fns {
		if c.fn != nil && !c.fn.Dep {
			return true
		}
	}
	return false
}

// captured applies the summary of a closure at the place where it is made, to the values it
// captured (C-7). A closure that is given to another function, stored or returned is
// called where it cannot be seen from here: what the call would do with what it captured is
// done here, and it is taken to be called (assumed_call). A closure that is only called in this
// function (the call, go, defer) is seen by the call, which has the values: nothing is done.
//
// Not applied: what the closure throws, and its result, which are for the place that calls it;
// the closure's own parameters, which are what the caller gives it (nothing is known of them
// here: they carry nothing). The two that are not applied are said, if they depend on the
// values captured.
func (s *state) captured(in *sg.Instr) {
	if len(in.Args) == 0 || !in.Escapes || in.IR == nil || in.IR.Func == "" {
		return
	}
	fn := s.eng.prog.ByID[string(in.IR.Func)]
	if fn == nil || len(in.Args) != len(fn.FreeVars) {
		return
	}
	if s.coveredByModel(in) {
		return // the call it is given to applies it, with what it captured: nothing is assumed
	}
	if s.coveredByCalls(in, fn) {
		s.noteAppliedByCalls(in, fn, nil)
		return // every call that may reach it binds what it captured (the make_closure here): applying it here counts it twice
	}
	if reached, ok := s.coveredByCarried(in, fn); ok {
		s.noteAppliedByCalls(in, fn, reached)
		return // every call that may reach it is given it by the functions it is passed to, and binds what it carries (capcells.go)
	}
	sigOf := func() int {
		sum := 1
		for _, v := range in.Args {
			for _, l := range s.locs(v) {
				sum += s.rootVer[l.Root]
			}
		}
		return sum
	}
	// the cells of the captured values are all it reads: if none grew, there is nothing to add
	before := sigOf()
	if prev, ok := s.callSigs[in]; ok && prev == before {
		return
	}
	s.applyMade(in, fn)
	if s.callSigs == nil {
		s.callSigs = map[*sg.Instr]int{}
	}
	if sigOf() == before {
		s.callSigs[in] = before
	} else {
		delete(s.callSigs, in)
	}
}

func (s *state) applyMade(in *sg.Instr, fn *sg.Func) {
	sum := s.sumOf(fn)
	if sum == nil {
		return // not analysed yet; a later round picks it up
	}
	declared := len(fn.Params)
	if !s.eng.usesCaptures(sum, declared) {
		return
	}
	detail := "assumed_call: the closure made here is given to another function, stored or returned: where it is called is not seen, and what it captured is applied here, as if it were called"
	if capturedDepends(sum, declared, OutThrow) {
		detail += "; what it throws is not applied"
	}
	if capturedDepends(sum, declared, OutResult) {
		detail += "; what it returns is not applied"
	}
	s.noteAssumedCall(in, fn)
	u := s.newNote(in, KindAssumedCall, detail, s.eng.funcID(fn))
	args := make([]*sg.Value, declared)
	for i := range args {
		args[i] = &sg.Value{Kind: sg.KUndef}
	}
	cc := &callCtx{in: in, args: args, made: true}
	s.applySummary(cc, fn, in.Args, []*Uncertainty{u}, nil)
}

// capturedDepends reports whether an output of the kind carries something of the values the
// function captured (the parameters after the declared ones).
func capturedDepends(sum *Summary, declared int, kind string) bool {
	for _, o := range sum.Outputs {
		if o.Kind != kind {
			continue
		}
		for _, oe := range o.Elems {
			if oe.E.Kind == Param && int(oe.E.Param) >= declared {
				return true
			}
		}
	}
	return false
}

// noteNarrowed says on the uncertainty of a call that its candidates were narrowed to the functions that flow to
// the receiver (internal/valuecalls), and the assumption it rests on.
func (s *state) noteNarrowed(u *Uncertainty, ci *sg.Instr) {
	c := ci.Callee
	if c == nil || c.NarrowedFrom == 0 {
		return
	}
	u.NarrowedFrom = c.NarrowedFrom
	u.Basis = c.NarrowBasis
	u.Detail += fmt.Sprintf("; the candidates were narrowed from %d to %d (%s)", c.NarrowedFrom, len(c.Candidates), c.NarrowFrom)
	if c.NarrowBasis == ir.BasisClosedWorldEntry {
		u.Detail += "; basis closed_world_entry: the program was read as one that starts at its entry point, so a call from outside it is not counted"
	}
}
