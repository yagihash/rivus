package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A note of the order (seqmark.go) is kept or dropped when the finding is made, after the fixed point: a note that is made
// during it would be dropped while the set is small and not made again when it grows. Only a shape in which the order
// cannot change the result drops it (testdata/go/cases/seqorder: the N cases); what cannot be decided is kept. The answer
// comes from the shape of the function alone (not from the order of the iteration, nor from the time), so it is the same in
// every run. What is decided so far is the shapes that close inside one function:
//
//   - a range over an array that is a value: the loop goes over a copy, so what the loop writes is not read by it;
//   - a channel that is made in the function and used by nothing but sends, receives and close (no call, no closure, no
//     go, not stored, not returned), with one send that is not in a loop: whichever receive gets the value, it is that
//     one's, and the receives all see it.
//
// A range over a slice, an array behind a pointer or a map, a channel that leaves the function, and a note without a mark
// stay as they are.

// seqKeeper decides the notes of one finding; it keeps what it has found out of a channel (a finding has few of them).
type seqKeeper struct {
	chans map[*sg.Value]bool
}

// keepSeqNotes returns the steps with the notes of the order that cannot matter taken off (a copy of the notes: they are
// shared with the other paths).
func keepSeqNotes(steps []Step) []Step {
	var k seqKeeper
	for i := range steps {
		ns := steps[i].Notes
		var out []*Uncertainty
		for j, n := range ns {
			if n == nil || n.seq == nil || k.keep(n.seq) {
				if out != nil {
					out = append(out, n)
				}
				continue
			}
			if out == nil {
				out = append(make([]*Uncertainty, 0, len(ns)), ns[:j]...)
			}
		}
		if out != nil {
			steps[i].Notes = out
		}
	}
	return steps
}

// keep reports whether the note of the mark stays.
func (k *seqKeeper) keep(m *seqMark) bool {
	in := m.in
	if in == nil || in.Block == nil || in.Block.Func == nil || hasExceptionEdge(in.Block.Func) {
		return true
	}
	if in.Op == ir.OpIndexLoad {
		return !isArrayValue(in.Args[0])
	}
	v := m.root.V
	if m.root.Idx != -1 || v == nil || v.Instr == nil || v.Instr.Block == nil || v.Instr.Block.Func != in.Block.Func {
		return true
	}
	if r, ok := k.chans[v]; ok {
		return r
	}
	if k.chans == nil {
		k.chans = map[*sg.Value]bool{}
	}
	r := !oneSendOnly(v)
	k.chans[v] = r
	return r
}

// isArrayValue reports whether the value is an array (not a pointer to one, not a slice).
func isArrayValue(v *sg.Value) bool {
	t := string(v.Type)
	return strings.HasPrefix(t, "[") && !strings.HasPrefix(t, "[]")
}

func hasExceptionEdge(fn *sg.Func) bool {
	for _, b := range fn.Blocks {
		for _, e := range b.Edges {
			if e.Kind == ir.EdgeException || e.Kind == ir.EdgeDefer {
				return true
			}
		}
	}
	return false
}

// oneSendOnly reports whether v is a channel made in its function that is used by nothing but sends, receives, close, len
// and cap, and sent to by one instruction that is not in a loop.
func oneSendOnly(v *sg.Value) bool {
	mk := v.Instr
	if mk.Op != ir.OpAlloc || !strings.HasPrefix(string(v.Type), "chan ") {
		return false
	}
	var send *sg.Instr
	for _, b := range mk.Block.Func.Blocks {
		for _, in := range b.Instrs {
			for k, a := range in.Args {
				if a != v {
					continue
				}
				if in.Op != ir.OpCall || in.Callee == nil || k != 0 {
					return false
				}
				switch in.Callee.Symbol {
				case symChanSend:
					if send != nil || hasValue(in.Args[1:], v) {
						return false
					}
					send = in
				case symChanRecv, "builtin.close", "builtin.len", "builtin.cap":
				default:
					return false
				}
			}
		}
	}
	return send != nil && !inLoop(send.Block)
}

// inLoop reports whether the block can run again after it ran.
func inLoop(b *sg.Block) bool {
	seen := map[*sg.Block]bool{}
	stack := append([]*sg.Block(nil), b.Succs...)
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
