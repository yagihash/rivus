package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The cells of a function have no order of their own: a write adds to what a cell holds and a read sees all of it, so
// `b := a; a[0] = source(); sink(b[0])` (a is an array: b is a copy) reports a flow, where the write runs after the copy.
// The reads of one kind of cell are made to look at the order, from the control flow graph of the function alone:
//
//   - the cells are the allocs (a variable whose address is taken, an array or a struct that is a value) whose address does
//     not leave the instructions that load, store, and take a field, an index or an address of it: it is not given to a
//     call, stored, returned, captured by a closure or sent. What writes such a cell is one of these instructions, and
//     runs where it is. A cell whose address leaves is written at times that are not seen from here (a call, a goroutine,
//     a closure called later), and it is read as before;
//   - each write to such a cell is recorded with the instruction that makes it (the targets of add, plainExists and
//     addsNothing: an element that is in the cell already is a write too, for a read may be reached by this one only);
//   - a load (OpLoad) does not see the elements of such a cell where no instruction that wrote it can run before the load:
//     a write that is in a block that the load's block cannot be reached from, or that comes after the load in the same
//     block, with no way back (a loop) to it.
//
// Where the function has exception edges (Dart), closure environments (Rust), too many blocks, or a write that is not made
// by an instruction (a seed), nothing is left out: this only takes away the flows that cannot be, never one that can.
// The answer comes from the graph only (the order of the iteration of the fixed point plays no part), so it is the same
// in every run.

// maxOrderBlocks is the number of blocks above which the order is not looked at (the reach of a block is a set of blocks).
const maxOrderBlocks = 4096

// maxCellWriters is the number of instructions that write one cell above which all of its writes are taken to be possible
// anywhere.
const maxCellWriters = 64

type cellOrder struct {
	cells  map[Root]*cellWrites
	reach  map[*sg.Block][]uint64 // the blocks that can run after the block (one or more edges away)
	cur    *sg.Instr              // the instruction being transferred (nil: not in one)
	readAt *sg.Instr              // the load whose read is being made
}

type cellWrites struct {
	by  map[*sg.Instr]struct{}
	any bool // a write that is not tied to an instruction, or too many: every read sees it
}

// initOrder finds the cells whose reads look at the order. Called once the locations are final.
func (s *state) initOrder() {
	s.order = nil
	if s.eng.prog.HasExceptions || s.eng.prog.HasEnv || len(s.fn.Blocks) > maxOrderBlocks {
		return
	}
	for _, b := range s.fn.Blocks {
		for _, e := range b.Edges {
			if e.Kind == ir.EdgeException || e.Kind == ir.EdgeDefer {
				return
			}
		}
	}
	var cells map[Root]*cellWrites
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != ir.OpAlloc || len(in.Dsts) != 1 {
				continue
			}
			if s.addressStays(in.Dsts[0]) {
				if cells == nil {
					cells = map[Root]*cellWrites{}
				}
				cells[own(in.Dsts[0])] = &cellWrites{}
			}
		}
	}
	if cells != nil {
		s.order = &cellOrder{cells: cells}
	}
}

// uses is the instructions that use each value of the function (made when needed).
func (s *state) uses() map[*sg.Value][]*sg.Instr {
	if s.useIndex == nil {
		s.useIndex = map[*sg.Value][]*sg.Instr{}
		for _, blk := range s.fn.Blocks {
			for _, in := range blk.Instrs {
				for _, a := range in.Args {
					if a != nil {
						s.useIndex[a] = append(s.useIndex[a], in)
					}
				}
			}
		}
	}
	return s.useIndex
}

// addressStays reports whether every use of the address v is a load or a store through it, a field or an index of it, or a
// derived address (addr_of), which is looked at the same way.
func (s *state) addressStays(v *sg.Value) bool {
	use := s.uses()
	seen := map[*sg.Value]bool{}
	work := []*sg.Value{v}
	for len(work) > 0 {
		x := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[x] {
			continue
		}
		seen[x] = true
		for _, u := range use[x] {
			if len(u.Args) == 0 || u.Args[0] != x || hasValue(u.Args[1:], x) {
				return false
			}
			switch u.Op {
			case ir.OpLoad, ir.OpStore, ir.OpFieldLoad, ir.OpFieldStore, ir.OpIndexLoad, ir.OpIndexStore:
			case ir.OpAddrOf:
				if u.IR == nil || u.IR.Global != "" {
					return false
				}
				work = append(work, u.Dsts...)
			default:
				return false
			}
		}
	}
	return true
}

// noteWrite records that the instruction being transferred writes (or tries to write) the cell of the root.
func (s *state) noteWrite(r Root) {
	o := s.order
	if o == nil {
		return
	}
	c := o.cells[r]
	if c == nil || c.any {
		return
	}
	if o.cur == nil {
		c.any = true
		return
	}
	if _, ok := c.by[o.cur]; ok {
		return
	}
	if len(c.by) >= maxCellWriters {
		c.any, c.by = true, nil
		return
	}
	if c.by == nil {
		c.by = map[*sg.Instr]struct{}{}
	}
	c.by[o.cur] = struct{}{}
}

// unseenAtRead reports whether the load being transferred cannot see what is in the cell of the root: the cell is one that
// keeps its address and no write to it can run before the load.
func (s *state) unseenAtRead(r Root) bool {
	o := s.order
	if o == nil || o.readAt == nil {
		return false
	}
	c := o.cells[r]
	if c == nil || c.any {
		return false
	}
	for w := range c.by {
		if s.canRunBefore(w, o.readAt) {
			return false
		}
	}
	return true
}

// canRunBefore reports whether w may run, in some run of the function, before r runs (or is r).
func (s *state) canRunBefore(w, r *sg.Instr) bool {
	if w == r {
		return true
	}
	if w.Block == r.Block && w.Index < r.Index {
		return true
	}
	return s.blockReaches(w.Block, r.Block)
}

// blockReaches reports whether control can go from the end of a to the start of b, over one edge or more.
func (s *state) blockReaches(a, b *sg.Block) bool {
	o := s.order
	set, ok := o.reach[a]
	if !ok {
		n := len(s.fn.Blocks)
		set = make([]uint64, (n+63)/64)
		var work []*sg.Block
		mark := func(x *sg.Block) {
			if x.Index < 0 || x.Index >= n || set[x.Index/64]&(1<<(x.Index%64)) != 0 {
				return
			}
			set[x.Index/64] |= 1 << (x.Index % 64)
			work = append(work, x)
		}
		for _, x := range a.Succs {
			mark(x)
		}
		for len(work) > 0 {
			x := work[len(work)-1]
			work = work[:len(work)-1]
			for _, y := range x.Succs {
				mark(y)
			}
		}
		if o.reach == nil {
			o.reach = map[*sg.Block][]uint64{}
		}
		o.reach[a] = set
	}
	return b.Index >= 0 && b.Index < len(set)*64 && set[b.Index/64]&(1<<(b.Index%64)) != 0
}
