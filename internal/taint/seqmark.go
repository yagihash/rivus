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
