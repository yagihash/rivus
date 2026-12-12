package taint

import (
	"github.com/yagihash/rivus/internal/ir"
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

// sharedCellsStoredIn are the common cells of what is stored in the variable v (an alloc): the end of a channel that
// the variable holds, or a clone of it (the result of a call whose model is an alias of its receiver, which
// carries the cells of the receiver). The variable then has the cell as one of its locations, so that what is
// written through it is read through every other holder of the cell.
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
