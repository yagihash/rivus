package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// Three orders that the analysis does not see, and that make a flow where the program has none (a store does not take away
// what was in the cell before, the iterations of a loop have no order, a channel has no order of arrival). Each is told
// where it is seen: an uncertainty of the whole program, at the instruction that reads (or calls) with it. It is made from
// the instructions of the function and the locations alone, before the fixed point runs, so it is the same in every run.
//
//   - range: the loop writes (index_store) to the container it reads by the index of the loop (a range over a slice or an array
//     is that: go/ssa lowers it to an index loop), at another index than the read's. A later iteration reads what an earlier one
//     wrote, and the write does not take away the element that was there. kind container_element_imprecision, at the read.
//   - defer in a loop: an argument or the receiver of the deferred call is read from a container by an index that changes
//     with the loop. The calls run when the function returns, last first, and the later one overwrites the earlier.
//     kind container_element_imprecision, at the call.
//   - channel: the function sends more than once to the channel (a send in a loop is more than once) and receives from it.
//     The first value sent is the first received, and the analysis keeps no order. kind concurrency, at the receive.
//
// Only Go has these shapes with this meaning. Where nothing of the kind is in the function, nothing is made.

// maxSeqBlocks is the number of blocks above which a function is not searched (the loops are found by walking the graph): its
// notes are made without the search, as when the work limit is reached.
const maxSeqBlocks = 4096

// seqWorkLimit is the number of steps (a block visited in a walk of the graph, an instruction looked at, a send compared) that
// the search of one function may take. It counts steps, not time, so it is the same in every run. It runs outside FuncTimeout
// and the Budget of analyze, so it needs its own bound. It is a variable so that a test can lower it.
//
// When the limit is reached, the search stops and what is not decided is noted (a note that may not be needed, not a note that
// is missing): the detail of the note says that the search was cut and where.
var seqWorkLimit = 1 << 18

func (s *state) noteSequenceUnseen() {
	if s.inDep() || s.fn == nil || !strings.HasSuffix(s.fn.Pos.File, ".go") {
		return
	}
	var reads, defers, recvs, sends []*sg.Instr
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.OpIndexLoad {
				reads = append(reads, in)
				continue
			}
			if in.Op != ir.OpCall || in.Callee == nil {
				continue
			}
			if in.IR != nil && in.IR.Defer {
				defers = append(defers, in)
			}
			if !reservedShapeOK(in) {
				continue
			}
			switch in.Callee.Symbol {
			case symChanRecv:
				recvs = append(recvs, in)
			case symChanSend:
				sends = append(sends, in)
			}
		}
	}
	if len(reads) == 0 && len(defers) == 0 && len(recvs) == 0 {
		return
	}
	loops := &seqLoops{s: s, limit: seqWorkLimit, cut: len(s.fn.Blocks) > maxSeqBlocks}
	for _, in := range reads {
		s.noteRangeWrite(in, loops)
	}
	for _, in := range defers {
		s.noteDeferInLoop(in, loops)
	}
	for _, in := range recvs {
		s.noteChanRecv(in, sends, loops)
	}
}

// seqLoops answers whether a block is in a loop, and which blocks are in the loop of a block, from the edges of the function.
// It also keeps the count of the steps of the search of the function (work against limit); cut is set once the limit is reached
// (or the function is too large to search), and from then on every question is answered on the side that makes a note.
type seqLoops struct {
	s     *state
	body  map[*sg.Block]map[*sg.Block]bool
	reach map[*sg.Block]map[*sg.Block]bool
	work  int
	limit int
	cut   bool
}

// spend takes n steps from the limit; false (and cut) when the limit is reached.
func (l *seqLoops) spend(n int) bool {
	if l.cut {
		return false
	}
	l.work += n
	if l.work > l.limit {
		l.cut = true
		return false
	}
	return true
}

// cutDetail ends the detail of a note that is made while the search is cut.
func (l *seqLoops) cutDetail() string {
	if !l.cut {
		return ""
	}
	return " [the search of this function was cut at the limit of " + itoa(l.limit) + " steps (or the function has more than " +
		itoa(maxSeqBlocks) + " blocks): this is noted without being decided, and may not be needed]"
}

// inLoop reports whether b is on a cycle; true when the search is cut (the side that makes a note).
func (l *seqLoops) inLoop(b *sg.Block) bool {
	return len(l.of(b)) > 0 || l.cut
}

// of is the blocks of the loop that b heads or is in: the ones that b can reach and that can reach b (b included). Empty
// when b is not on a cycle, or when the search is cut.
func (l *seqLoops) of(b *sg.Block) map[*sg.Block]bool {
	if m, ok := l.body[b]; ok {
		return m
	}
	fwd := l.reachFrom(b)
	var out map[*sg.Block]bool
	if fwd[b] {
		bwd := reachSet(b, func(x *sg.Block) []*sg.Block { return x.Preds }, l)
		out = map[*sg.Block]bool{b: true}
		for x := range fwd {
			if bwd[x] {
				out[x] = true
			}
		}
	}
	if l.cut {
		return nil
	}
	if l.body == nil {
		l.body = map[*sg.Block]map[*sg.Block]bool{}
	}
	l.body[b] = out
	return out
}

// reachFrom is the blocks reached from b over one edge or more (nil when the search is cut), kept for the next question.
func (l *seqLoops) reachFrom(b *sg.Block) map[*sg.Block]bool {
	if m, ok := l.reach[b]; ok {
		return m
	}
	m := reachSet(b, func(x *sg.Block) []*sg.Block { return x.Succs }, l)
	if l.cut {
		return nil
	}
	if l.reach == nil {
		l.reach = map[*sg.Block]map[*sg.Block]bool{}
	}
	l.reach[b] = m
	return m
}

// reachSet is the blocks reached over one edge or more (b itself only when it is on a cycle). Each block taken from the work
// list is a step of l; it stops, with what it has, when the limit is reached.
func reachSet(b *sg.Block, next func(*sg.Block) []*sg.Block, l *seqLoops) map[*sg.Block]bool {
	seen := map[*sg.Block]bool{}
	work := append([]*sg.Block(nil), next(b)...)
	for len(work) > 0 {
		x := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[x] {
			continue
		}
		if !l.spend(1 + len(x.Succs)) {
			return seen
		}
		seen[x] = true
		work = append(work, next(x)...)
	}
	return seen
}

func rootsOf(ls []Loc) map[Root]bool {
	m := map[Root]bool{}
	for _, l := range ls {
		m[l.Root] = true
	}
	return m
}

func sharesRoot(a map[Root]bool, ls []Loc) bool {
	for _, l := range ls {
		if a[l.Root] {
			return true
		}
	}
	return false
}

// noteRangeWrite: rd is an index_load. go/ssa lowers the range of a slice, an array and a pointer to an array to a loop over an
// index, so the element read of the range is an index_load whose index is a phi of the loop. It is noted when the loop writes
// (index_store) to the same container at another index: the writes are to elements that later iterations read.
func (s *state) noteRangeWrite(rd *sg.Instr, loops *seqLoops) {
	if len(rd.Args) < 2 || rd.IR == nil || rd.IR.Keyed || rd.IR.Elem != 0 || !s.loopVarying(rd.Args[1], loops, 0) {
		return
	}
	body := loops.of(rd.Block)
	cont := rootsOf(s.locs(rd.Args[0]))
	if (len(body) == 0 && !loops.cut) || len(cont) == 0 {
		return
	}
	note := func(w *sg.Instr) {
		where := ""
		if w != nil {
			where = " (at line " + itoa(w.Pos.Line) + ")"
		}
		u := s.newNote(rd, KindContainerImprecision,
			"range_write: the loop writes to the container it reads by the index of the loop"+where+": the order of the iterations is not followed, "+
				"and a write does not take away the element that was there, so what the loop reads may be the one before the write (more flows than there are)"+loops.cutDetail(), "")
		// the element read of a range has no place of its own (go/ssa gives the index load none): the place of the
		// address it was made from, or of the write
		if u.pos.IsZero() {
			u.pos = rd.AddrPos
		}
		if u.pos.IsZero() && w != nil {
			u.pos = w.Pos
		}
	}
	if loops.cut {
		note(nil)
		return
	}
	for _, b := range s.fn.Blocks {
		if !body[b] {
			continue
		}
		if !loops.spend(len(b.Instrs)) {
			note(nil)
			return
		}
		for _, w := range b.Instrs {
			// the same index as the read: each iteration writes the element it reads, and no later one reads it
			if w.Op != ir.OpIndexStore || len(w.Args) < 3 || w.IR == nil || w.IR.Keyed || w.Args[1] == rd.Args[1] || !sharesRoot(cont, s.locs(w.Args[0])) {
				continue
			}
			note(w)
			return
		}
	}
}

// noteDeferInLoop: call is a deferred call.
func (s *state) noteDeferInLoop(call *sg.Instr, loops *seqLoops) {
	if !loops.inLoop(call.Block) {
		return
	}
	for _, a := range call.Args {
		if s.variesByLoopIndex(a, loops, 0) {
			s.newNote(call, KindContainerImprecision,
				"defer_in_loop: this deferred call is made in a loop, with a value read from a container by an index that changes with the loop: "+
					"the calls run when the function returns, last first, and the order is not followed (more flows than there are)"+loops.cutDetail(), "")
			return
		}
	}
}

// variesByLoopIndex reports whether v is read (through copies, conversions and fields) from a container by an index that is a
// phi in a loop, or computed from one.
func (s *state) variesByLoopIndex(v *sg.Value, loops *seqLoops, depth int) bool {
	if v == nil || v.Instr == nil || depth > 6 {
		return false
	}
	in := v.Instr
	switch in.Op {
	case ir.OpIndexLoad:
		return len(in.Args) >= 2 && in.IR != nil && in.IR.Elem == 0 && s.loopVarying(in.Args[1], loops, 0)
	case ir.OpCopy, ir.OpConvert, ir.OpFieldLoad, ir.OpLoad:
		return len(in.Args) > 0 && s.variesByLoopIndex(in.Args[0], loops, depth+1)
	}
	return false
}

// loopVarying reports whether v is a phi of a block in a loop, or is computed from one.
func (s *state) loopVarying(v *sg.Value, loops *seqLoops, depth int) bool {
	if v == nil || v.Instr == nil || depth > 6 {
		return false
	}
	in := v.Instr
	if in.Op == sg.OpPhi {
		return loops.inLoop(in.Block)
	}
	switch in.Op {
	case ir.OpLoad, ir.OpCall, ir.OpAlloc, ir.OpIndexLoad, ir.OpFieldLoad:
		return false
	}
	for _, a := range in.Args {
		if s.loopVarying(a, loops, depth+1) {
			return true
		}
	}
	return false
}

// noteChanRecv: recv is a receive from a channel; sends are the sends of the function. A send counts when it can run before
// the receive: it is before the receive in the same block, or its block reaches the block of the receive (over a loop too).
// The sends after the receive, and the ones in a branch that does not lead to it, do not change which value it gets. A send
// in a loop that reaches the receive is more than one.
func (s *state) noteChanRecv(recv *sg.Instr, sends []*sg.Instr, loops *seqLoops) {
	if len(recv.Args) == 0 {
		return
	}
	ch := rootsOf(s.locs(recv.Args[0]))
	n := 0
	for _, snd := range sends {
		if !loops.spend(1) {
			n = 2 // cut: the side that makes a note
			break
		}
		if len(snd.Args) == 0 || !sharesRoot(ch, s.locs(snd.Args[0])) {
			continue
		}
		before := false
		if snd.Block == recv.Block {
			before = instrIndex(snd) < instrIndex(recv)
		}
		inLoop := loops.inLoop(snd.Block)
		if !before && !loops.cut {
			before = loops.reachFrom(snd.Block)[recv.Block]
		}
		if loops.cut {
			n = 2
			break
		}
		if !before {
			continue
		}
		n++
		if inLoop {
			n++ // a send in a loop is more than one
		}
	}
	if n < 2 {
		return
	}
	s.newNote(recv, KindConcurrency,
		"channel_order: the function sends more than once to the channel it receives from here: the values arrive in the order they were sent, "+
			"and the order is not followed, so the value received may be any of them (more flows than there are)"+loops.cutDetail(), "")
}

// instrIndex is the place of in in its block.
func instrIndex(in *sg.Instr) int {
	for i, x := range in.Block.Instrs {
		if x == in {
			return i
		}
	}
	return -1
}
