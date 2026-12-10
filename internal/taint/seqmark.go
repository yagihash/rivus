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
//
// In Dart the notes of a write into a collection (index_store, which a `yield` is too), of the return of what a generator
// yielded and of the read of a `for` / `await for` (iter.next) are marked the same way. The extractor gives the loop's
// instructions the position of the loop and the implicit return of a generator the position of its body, so that the notes
// have a place (they had 0:0).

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

// cellStable reports whether the variable (the alloc of a cell of the caller) is, at the `go` call, what it is for good: every
// use of it is a load, a store that runs before the call and cannot run again after it (not in a loop with it), or the capture
// by the closure of the call. Anything else (another closure, an address taken, a call) may write it later.
func cellStable(cell *sg.Value, call *sg.Instr) bool {
	fn := call.Block.Func
	if cell.Kind != sg.KResult || cell.Instr == nil || cell.Instr.Op != ir.OpAlloc || cell.Instr.Block.Func != fn || len(call.Args) == 0 {
		return false
	}
	for _, b := range fn.Blocks {
		for _, u := range b.Instrs {
			if !hasValue(u.Args, cell) {
				continue
			}
			switch {
			case u.Op == ir.OpLoad && u.Args[0] == cell:
			case u.Op == ir.OpStore && u.Args[0] == cell && u.Args[1] != cell:
				if !storeBeforeCall(u, call) {
					return false
				}
			case u.Op == ir.OpMakeClosure && len(u.Dsts) == 1 && u.Dsts[0] == call.Args[0]:
			default:
				return false
			}
		}
	}
	return true
}

// storeBeforeCall reports whether the store runs before the call, and cannot run after it.
func storeBeforeCall(st, call *sg.Instr) bool {
	if st.Block == call.Block {
		return st.Index < call.Index && !inLoop(call.Block)
	}
	return blockReachesBlock(st.Block, call.Block) && !blockReachesBlock(call.Block, st.Block)
}

// blockReachesBlock reports whether control can go from the end of a to the start of b (one edge or more).
func blockReachesBlock(a, b *sg.Block) bool {
	seen := map[*sg.Block]bool{}
	stack := append([]*sg.Block(nil), a.Succs...)
	for len(stack) > 0 {
		x := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if x == b {
			return true
		}
		if seen[x] {
			continue
		}
		seen[x] = true
		stack = append(stack, x.Succs...)
	}
	return false
}

// goMark is the mark of the note of a `go` statement: what the callee is given, when that is channels and values that it can
// only read (a value that is not an address, or a captured variable that the closure only loads and the caller does not write after the call). Where the call is given
// anything else (an address, another function value), or no channel, there is no mark and the note stays. The other judgement, of a parameter that the sink reads as a copy, is copiedParam
// (gocopied.go).
func goMark(ci *sg.Instr) *seqMark {
	var chans []*sg.Value
	args := ci.Args
	if ci.Static != nil && ci.Callee != nil && ci.Callee.Kind == ir.CalleeValue {
		if ci.Bindings == nil || len(ci.Bindings) != len(ci.Static.FreeVars) || len(args) == 0 {
			return nil
		}
		args = args[1:] // the closure
		for j, b := range ci.Bindings {
			if isChanType(b) {
				chans = append(chans, b)
				continue
			}
			if !b.IsPointerLike() {
				continue
			}
			// a captured variable: the closure only loads it, and the caller does not write it after the `go` (or in a loop)
			if !onlyLoaded(ci.Static, ci.Static.FreeVars[j]) || !cellStable(b, ci) {
				return nil
			}
			if isCellType(b) {
				chans = append(chans, b)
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

// isGeneratedResult reports whether v is the collection that a Dart generator (`sync*`, `async*`) yields into: the extractor
// makes it as an alloc of the type "generated", and each `yield` stores into it.
func isGeneratedResult(v *sg.Value) bool {
	in := v.Instr
	return in != nil && in.Op == ir.OpAlloc && in.IR != nil && in.IR.Generated
}
