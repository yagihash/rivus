package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The notes of the hops of a range and of a channel operation (a send, a receive, a select) are about the order of the
// elements or of the values: container_element_imprecision and concurrency. Some of the shapes they are made for do not
// depend on the order at all (testdata/go/cases/seqorder: the N cases). To tell them apart after the analysis, the note
// of such a hop is marked with what it is about: the root of the container or of the channel that the hop reads or
// writes, and the instruction that does it. The mark only says that; it decides nothing. A note without a mark (a map
// key, a string, a sort, an append) is not about the order and is kept as it is.

// seqMark is what a note of the order says about its hop.
type seqMark struct {
	root  Root      // the container or the channel the instruction reads (or writes, when write is set)
	in    *sg.Instr // the range or the channel operation
	write bool      // a send: the hop writes the root
	// goChans, for the note of a `go` statement (the order of the callee's effects): the channels (or the variables that hold them)
	// that the call is given, with nothing else that the callee could write through. The root is not used then.
	goChans []*sg.Value
}

// seqCtx is the range or the channel operation being transferred.
type seqCtx struct {
	in    *sg.Instr
	write bool
}

// seqFor makes the hops of the instruction put marks on their notes; the function it returns ends that.
func (s *state) seqFor(in *sg.Instr, write bool) func() {
	prev := s.seqAt
	s.seqAt = &seqCtx{in: in, write: write}
	return func() { s.seqAt = prev }
}

// markSeq returns the hop with the notes of the order marked (a copy of the notes: they are shared with the other hops
// of the instruction, which have other roots). src is the root the hop reads and dst the one it writes.
func (s *state) markSeq(w *why, src, dst Root) *why {
	if w == nil || s.seqAt == nil {
		return w
	}
	ns := w.notes()
	var out []*Uncertainty
	for i, n := range ns {
		if n == nil || n.seq != nil || (n.Kind != KindContainerImprecision && n.Kind != KindConcurrency) {
			continue
		}
		if out == nil {
			out = append([]*Uncertainty(nil), ns...)
		}
		c := *n
		c.seq = &seqMark{root: src, in: s.seqAt.in, write: s.seqAt.write}
		if s.seqAt.write {
			c.seq.root = dst
		}
		out[i] = &c
	}
	if out != nil {
		w.setNotes(out)
	}
	return w
}

// isRangeIndex reports whether v is the index of a range over a slice or an array: go/ssa counts such a loop with the variable
// "rangeindex" and reads the element at its value (a load of the variable, or the sum that the loop made of it and its step), so the read has no marker of its own in the IR but this.
func isRangeIndex(v *sg.Value) bool {
	in := v.Instr
	if in == nil || len(in.Args) == 0 {
		return false
	}
	if in.Op == ir.OpBinop && in.IR != nil && in.IR.Operator == "+" {
		return in.Args[0].Name == "rangeindex"
	}
	return in.Op == ir.OpLoad && in.Args[0].Name == "rangeindex"
}

// goMark is the mark of the note of a `go` statement: what the callee is given, when that is channels and values that it can
// only read (a value that is not an address, or a captured variable that the closure only loads). Where the call is given
// anything else (an address, another function value), or no channel, there is no mark and the note stays.
func goMark(ci *sg.Instr) *seqMark {
	var chans []*sg.Value
	args := ci.Args
	if ci.Static != nil && ci.Callee != nil && ci.Callee.Kind == ir.CalleeValue {
		if ci.Bindings == nil || len(ci.Bindings) != len(ci.Static.FreeVars) || len(args) == 0 {
			return nil
		}
		args = args[1:] // the closure
		for j, b := range ci.Bindings {
			if isCellType(b) || isChanType(b) {
				chans = append(chans, b)
				if isCellType(b) && !onlyLoaded(ci.Static, ci.Static.FreeVars[j]) {
					return nil
				}
			} else {
				if b.IsPointerLike() && !onlyLoaded(ci.Static, ci.Static.FreeVars[j]) {
					return nil
				}
			}
		}
	} else if ci.Callee == nil || ci.Callee.Kind != ir.CalleeStatic || ci.Static == nil {
		return nil
	}
	for _, a := range args {
		switch {
		case isChanType(a):
			chans = append(chans, a)
		case a.IsPointerLike() || a.Kind == sg.KFunc || a.FuncRef() != nil:
			return nil
		}
	}
	if len(chans) == 0 {
		return nil
	}
	return &seqMark{in: ci, goChans: chans}
}
