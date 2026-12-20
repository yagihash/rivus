package taint

import (
	"strconv"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// sharedCellPath is the path of the cell that the fields named by a model's shared_fields have in common. The cell is
// below the result of the call, so each call has one of its own.
const sharedCellPath = "~shared"

// sharedCellOf is the common cell of a field that a model says is shared with others (`std::sync::mpsc::channel`:
// the Sender, field 0, and the Receiver, field 1, are one queue). The field is read from the result of the call, so
// the cell is made by that call: two channels have two cells.
func (s *state) sharedCellOf(in *sg.Instr) (Loc, bool) {
	if len(s.eng.sharedFields) == 0 || len(in.Args) == 0 || in.IR == nil {
		return Loc{}, false
	}
	src := in.Args[0]
	if src.Instr == nil || src.Instr.Op != ir.OpCall || len(src.Instr.Dsts) == 0 || src.Instr.Callee == nil {
		return Loc{}, false
	}
	if !s.eng.sharedFields[src.Instr.Callee.Symbol][in.IR.Field] {
		return Loc{}, false
	}
	return Loc{own(src.Instr.Dsts[0]), sharedCellPath}, true
}

// sharedResultCell is the common cell of a result of a call that gives several results (Go: `io.Pipe()` gives
// `(*PipeReader, *PipeWriter)`, the two ends of one pipe). A model's shared_fields numbers the results the way it numbers the
// fields of a tuple, so the results it names hold the one cell that the first result owns: what is written through one is
// read through the others, and a second call has a cell of its own.
func (s *state) sharedResultCell(in *sg.Instr, v *sg.Value) (Loc, bool) {
	if len(s.eng.sharedFields) == 0 || in.Op != ir.OpCall || len(in.Dsts) < 2 || in.Callee == nil {
		return Loc{}, false
	}
	shared := s.eng.sharedFields[in.Callee.Symbol]
	if len(shared) == 0 {
		return Loc{}, false
	}
	for i, d := range in.Dsts {
		if d == v && shared[strconv.Itoa(i)] {
			return Loc{own(in.Dsts[0]), sharedCellPath}, true
		}
	}
	return Loc{}, false
}

// sharedCellsStoredIn are the common cells of what is stored in the variable v (an alloc): the end of a channel that
// the variable holds, or a clone of it (the result of a call whose model is an alias of its receiver, which
// carries the cells of the receiver). The variable then has the cell as one of its locations, so that what is
// written through it is read through every other holder of the cell.
//
// It walks every store of the function for each alloc, and it runs for every language whenever a model has shared_fields.
// It was measured on a function with thousands of allocs and stores, and the walk did not show against the run to run
// difference, so no index by the destination of a store is kept.
func (s *state) sharedCellsStoredIn(v *sg.Value) []Loc {
	var out []Loc
	for _, st := range s.stores {
		if len(st.Args) < 2 || st.Args[0] != v {
			continue
		}
		for _, l := range s.locs(st.Args[1]) {
			if l.Path == sharedCellPath {
				out = append(out, l)
			}
		}
	}
	return out
}

// symClone is the call of `.clone()` that the Rust extractor writes, for every type.
const symClone = "std::clone::Clone::clone"

// clonedSharedCells are the common cells that a clone has: a clone of the end of a channel is another handle of the
// same queue (the clone of a Sender sends to what the Receiver of the original receives), so what was cloned and
// what it was cloned from have the cells in common. A clone of anything that holds no such cell has none.
func (s *state) clonedSharedCells(in *sg.Instr) []Loc {
	if len(s.eng.sharedFields) == 0 || in.Callee == nil || in.Callee.Symbol != symClone || len(in.Args) == 0 {
		return nil
	}
	var out []Loc
	for _, l := range s.locs(in.Args[0]) {
		if l.Path == sharedCellPath {
			out = append(out, l)
		}
	}
	return out
}

// throughHandle is where a call of a channel's end reaches: the end that the places hold is a handle to the queue,
// so the queue is what it points to ("*" below the place, for a function that reads the handle from its parameter, and
// the places that the pointer is known to point to). The places themselves stay: they are what a caller reads when the
// handle was not seen to be one.
func (s *state) throughHandle(locs []Loc) []Loc {
	out := append([]Loc(nil), locs...)
	out = append(out, suffix(locs, "*")...)
	out = append(out, s.pointees(locs)...)
	return out
}

// writeThroughHandle is throughHandle for a write: a handle that a function holds in a copy of what it was given (the
// environment of a closure, which it takes by value) is also the handle in the original, so the write is a write there too: it
// is what the summary of the function says to its callers.
func (s *state) writeThroughHandle(locs []Loc) []Loc {
	out := s.throughHandle(locs)
	for _, l := range out {
		if throughPointer(l.Path) {
			out = append(out, s.mirror(l, nil, false)...)
		}
	}
	return out
}

// queueOf gives the cells of the queues that the end of a channel (the destination of a send, the source of a receive)
// holds, and whether the call can reach a queue that this function does not follow: the end is not seen to be one of a channel
// that this function made (a captured end, an argument: no cell), or an end of the same queue was given to a place that is
// not followed (stored in a field: the environment of a closure that runs on its own).
func (s *state) queueOf(cc *callCtx, from, to model.Selector) (cells []Loc, unfollowed bool) {
	end := from
	if from.Kind == model.SelArg && from.Index != 0 || to.Kind != model.SelResult {
		end = to
	}
	for _, v := range s.selectVals(cc, end) {
		for _, l := range s.throughHandle(s.locs(v)) {
			if l.Path == sharedCellPath {
				cells = append(cells, l)
			}
		}
	}
	if len(cells) == 0 {
		return nil, true
	}
	esc := s.escapedCells()
	for _, c := range cells {
		if esc[c] {
			return cells, true
		}
	}
	return cells, false
}

// escapedCells are the common cells that an end of a channel was stored with in a field of something (`field_store`: the
// environment that a closure captures its variables in). What is done with the field there is not followed to the queue.
func (s *state) escapedCells() map[Loc]bool {
	if s.escaped != nil {
		return s.escaped
	}
	out := map[Loc]bool{}
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != ir.OpFieldStore || len(in.Args) < 2 {
				continue
			}
			for _, l := range s.locs(in.Args[len(in.Args)-1]) {
				if l.Path == sharedCellPath {
					out[l] = true
				}
			}
		}
	}
	if s.locsFinal {
		s.escaped = out
	}
	return out
}
