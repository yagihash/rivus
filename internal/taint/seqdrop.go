package taint

import (
	"strings"
	"sync"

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
//     one's, and the receives all see it;
//   - the same for a channel that is given to a `go`, a call or a closure (seqchan.go): the sends are counted across the
//     functions it goes to, and it is the same when there is one in all, not in a loop, for each channel that the root
//     of the hop can be.
//
// A function of Dart is decided by seqdart.go (a collection with one element); the exception edges that it has are not a reason to keep.
//
// A range over a slice, an array behind a pointer or a map, a channel that is stored, given back or reached through an
// interface (or any shape that seqchan.go does not decide), and a note without a mark stay as they are.

// seqKeeper decides the notes of one finding; it keeps what it has found out of a channel (a finding has few of them).
type seqKeeper struct {
	eng   *Engine
	chans map[*sg.Value]bool
	// what seqdart.go has found out of the functions of Dart
	uses map[*sg.Func]map[*sg.Value][]*sg.Instr
	gens map[*sg.Func]int
}

// keepSeqNotes returns the steps with the notes of the order that cannot matter taken off (a copy of the notes: they are
// shared with the other paths), and with the notes told apart that do not decide the flow (splitNotes).
func (e *Engine) keepSeqNotes(steps []Step) []Step {
	k := seqKeeper{eng: e}
	e.keepSeqNotesWith(&k, steps)
	return steps
}

// keepSeqNotesWith is keepSeqNotes with the keeper of the finding, for steps that are given to it a part at a time.
func (e *Engine) keepSeqNotesWith(k *seqKeeper, steps []Step) {
	for i := range steps {
		ns := steps[i].Notes
		var out []*Uncertainty
		for j, n := range ns {
			if n == nil || n.seq == nil || e.keepMark(k, n.seq) {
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
		// steps already told apart (a second call) keep the reference notes they have: splitNotes finds none left in Notes
		keep, ref := splitNotes(steps[i].Notes)
		steps[i].Notes = keep
		if len(ref) > 0 {
			steps[i].ReferenceNotes = append(append([]*Uncertainty(nil), steps[i].ReferenceNotes...), ref...)
		}
	}
}

// keepMark is k.keep, decided once for each mark: the steps of a path are made again when the output is written, and by then
// the program has changed (rivus analyze -db adds the candidates of function values), so a second answer could differ from the
// one that the finding was built on (its path_steps, its uncertainties).
func (e *Engine) keepMark(k *seqKeeper, m *seqMark) bool {
	e.seqKept.mu.Lock()
	r, ok := e.seqKept.m[m]
	e.seqKept.mu.Unlock()
	if ok {
		return r
	}
	r = k.keep(m)
	e.seqKept.mu.Lock()
	if e.seqKept.m == nil {
		e.seqKept.m = map[*seqMark]bool{}
	}
	e.seqKept.m[m] = r
	e.seqKept.mu.Unlock()
	return r
}

// seqDecisions are the answers of keepMark.
type seqDecisions struct {
	mu sync.Mutex
	m  map[*seqMark]bool
}

// keep reports whether the note of the mark stays.
func (k *seqKeeper) keep(m *seqMark) bool {
	in := m.in
	if in != nil && in.Block != nil && in.Block.Func != nil && m.goChans == nil && ir.LangOf(ir.FuncID(in.Block.Func.ID)) == ir.LangDart {
		return k.keepDart(m) // Dart: the exception edges are what it has, so the shapes of Go are not used (seqdart.go)
	}
	if in == nil || in.Block == nil || in.Block.Func == nil || hasExceptionEdge(in.Block.Func) {
		return true
	}
	if m.goChans != nil {
		for _, c := range m.goChans {
			if k.keepChan(c, in) {
				return true
			}
		}
		return false
	}
	if in.Op == ir.OpIndexLoad {
		// a keyed, folded or character read does not take an element by its position in the sequence, so the order of the
		// elements says nothing about it and the note stays.
		return !isArrayValue(in.Args[0]) || (in.IR != nil && (in.IR.Keyed || in.IR.Folded || in.IR.CharRead))
	}
	v := m.root.V
	if m.root.Idx != -1 || v == nil {
		return true
	}
	return k.keepChan(v, in)
}

// keepChan reports whether the note stays, for the channel (or the variable that holds it) v that the instruction in works on.
func (k *seqKeeper) keepChan(v *sg.Value, in *sg.Instr) bool {
	if r, ok := k.chans[v]; ok {
		return r
	}
	if k.chans == nil {
		k.chans = map[*sg.Value]bool{}
	}
	r := true
	if v.Instr != nil && v.Instr.Block != nil && v.Instr.Block.Func == in.Block.Func && oneSendOnly(v) {
		r = false
	} else if k.eng != nil && (isChanType(v) || isCellType(v)) {
		sets, ok := k.eng.chanSendSets(v)
		r = !(ok && oneSendEach(sets))
	}
	k.chans[v] = r
	return r
}

// isArrayValue reports whether the value is an array (not a pointer to one, not a slice). The type name tells it for an array
// type that is written out; a named array type (`type A [2]string`) has no name that tells it, so the class says it: a value
// that an index is read from and that is held by value is an array (a struct is not indexed).
func isArrayValue(v *sg.Value) bool {
	t := string(v.Type)
	if strings.HasPrefix(t, "[") {
		return !strings.HasPrefix(t, "[]")
	}
	return v.Class == ir.ClassStruct && !strings.HasPrefix(t, "*") && !strings.HasPrefix(t, "map[")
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
	// no check of the name of the type: a named channel type (`type C chan string`) has none that tells it; the sends below
	// (symChanSend on v as the channel) are what says that v is a channel
	if mk.Op != ir.OpAlloc {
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
