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
//     call, stored, returned, captured by a closure or sent (Rust: a static call of a function that has no body is let
//     through, for its borrow rules keep the callee from holding the address, and the call reads the cell where it is). What
//     writes such a cell is one of these instructions, and runs where it is. A cell whose address leaves is written at times
//     that are not seen from here (a call, a goroutine, a closure called later), and it is read as before, except where it
//     is the narrower cell of strongescaped.go;
//   - each write to such a cell is recorded with the instruction that makes it (the targets of add, plainExists and
//     addsNothing: an element that is in the cell already is a write too, for a read may be reached by this one only);
//   - a load (OpLoad) does not see the elements of such a cell where no instruction that wrote it can run before the load:
//     a write that is in a block that the load's block cannot be reached from, or that comes after the load in the same
//     block, with no way back (a loop) to it. A deferred call reads
//     when the function is left (deferexit.go).
//
// Where the function has exception edges (Dart), too many blocks, or a write that is not made by an instruction (a
// seed), nothing is left out (a cell whose address leaves through anything but a load, a store, a field, an index or a
// derived address, as a Rust closure environment's does, is dropped by addressStays and not ordered): this only takes
// away the flows that cannot be, never one that can.
// The answer comes from the graph only (the order of the iteration of the fixed point plays no part), so it is the same
// in every run.

// maxOrderBlocks is the number of blocks above which the order is not looked at (the reach of a block is a set of blocks).
// (a variable so that a test can lower it)
var maxOrderBlocks = 4096

// maxCellWriters is the number of instructions that write one cell above which all of its writes are taken to be possible
// anywhere.
const maxCellWriters = 64

type cellOrder struct {
	cells     map[Root]*cellWrites
	reach     map[*sg.Block][]uint64 // the blocks that can run after the block (one or more edges away)
	kills     map[killKey]bool       // memo of overwritten
	left      map[killKey]cellRead   // memo of leftBeforeOverwritten
	cur       *sg.Instr              // the instruction being transferred (nil: not in one)
	readAt    *sg.Instr              // the load whose read is being made
	coroutine bool                   // the function makes a coroutine that holds a variable by reference (cellcoroutine.go)
	callAt    *sg.Instr              // the call whose summary is being applied: it reads the cells a closure or a coroutine it is given captured
}

// cellWrites is what is known of the writes to one cell of the function.
type cellWrites struct {
	elems  map[elemKey]*elemWriters
	any    bool          // a write that is not tied to an instruction: every read sees every element
	strong []strongWrite // the stores that overwrite a place of the cell whole (found before the analysis runs: strong.go)
	// escaped is the address of a variable that other code is handed (strongescaped.go), nil for a cell that keeps it
	escaped *sg.Value
	// deferOrdered is a variable that closures write: only the order of the deferred calls is looked at (deferorder.go)
	deferOrdered bool
}

// elemKey is an element of a cell, as the cell holds it.
type elemKey struct {
	path string
	e    Elem
}

// elemWriters is the instructions that wrote (or tried to write) one element.
type elemWriters struct {
	by  map[*sg.Instr]struct{}
	any bool // too many: the element is taken to be written anywhere
}

type killKey struct {
	w, r *sg.Instr
	path string
	cell *cellWrites // one instruction writes, or reads, the same path of several cells
}

// initOrder finds the cells whose reads look at the order. Called once the locations are final.
func (s *state) initOrder() {
	s.order = nil
	if len(s.fn.Blocks) > maxOrderBlocks {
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
	holders := s.coroutineHolders()
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != ir.OpAlloc || len(in.Dsts) != 1 {
				continue
			}
			if holders[in.Dsts[0]] {
				if cells == nil {
					cells = map[Root]*cellWrites{}
				}
				cells[own(in.Dsts[0])] = &cellWrites{}
				continue
			}
			// the alloc of a map that goir/mapelem.go says is touched only by this function's lookups and updates (Index 1: the
			// map is held in a variable, so its address is stored, but no other code reads or writes it)
			if s.addressStays(in.Dsts[0]) || (in.IR != nil && in.IR.Elem == 1 && ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart) {
				if cells == nil {
					cells = map[Root]*cellWrites{}
				}
				cells[own(in.Dsts[0])] = &cellWrites{}
			}
		}
	}
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if s.dartObjectCall(in) && s.addressStays(in.Dsts[0]) {
				if cells == nil {
					cells = map[Root]*cellWrites{}
				}
				cells[own(in.Dsts[0])] = &cellWrites{}
			}
		}
	}
	cells = s.addEscapedCells(cells)
	cells = s.addDeferOrderedCells(cells)
	if cells != nil {
		s.order = &cellOrder{cells: cells, coroutine: holders != nil}
		s.initStrong()
	}
}

// uses is the instructions that use each value of the function (made when needed).
func (s *state) uses() map[*sg.Value][]*sg.Instr {
	if s.useIndex == nil {
		s.useIndex = usesIn(s.fn)
	}
	return s.useIndex
}

// usesIn is the instructions of fn that use each value.
func usesIn(fn *sg.Func) map[*sg.Value][]*sg.Instr {
	use := map[*sg.Value][]*sg.Instr{}
	for _, blk := range fn.Blocks {
		for _, in := range blk.Instrs {
			for _, a := range in.Args {
				if a != nil {
					use[a] = append(use[a], in)
				}
			}
		}
	}
	return use
}

// addressStays reports whether every use of the address v is a load or a store through it, a field or an index of it, or a
// derived address (addr_of), which is looked at the same way.
func (s *state) addressStays(v *sg.Value) bool { return s.addressStaysIn(v, false) }

// addressStaysIn is addressStays; with closuresStore, a closure that captures the address may store through it as well
// (deferorder.go).
func (s *state) addressStaysIn(v *sg.Value, closuresStore bool) bool {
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
			if u.Op == ir.OpCall {
				if results, keeps := s.callKeepsAddress(u, x); keeps {
					// a function of the project that keeps the address to itself, or hands it back (strongcall.go)
					work = append(work, results...)
					continue
				}
			}
			if s.coroutineField(u, x) {
				continue // an `async` block that captures it by reference (cellcoroutine.go)
			}
			if u.Op == ir.OpMakeClosure {
				// a closure that only reads it and is only called here: the call is the read (cellclosure.go)
				if !s.closureKeepsCell(u, x, closuresStore) {
					return false
				}
				continue
			}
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
			case ir.OpCopy:
				// Rust: the extractor puts a temporary between the address and its use (`let r = &s.g; *r`)
				work = append(work, u.Dsts...)
			case ir.OpCall:
				// Rust: a method of a function that has no body (the standard library: `s.g.clone()`, `s.g.len()`) is given the address
				// as its receiver and reads what is at it where the call is: a model's annotation reads the cell by unseenAtCall(fs,
				// cc.in), and what the model writes is recorded as a write of that call instruction. The borrow rules keep a callee from
				// holding the address past the call, and a write to the cell comes only from the instructions of this function.
				if !s.bodilessStaticCall(u) {
					return false
				}
			default:
				return false
			}
		}
	}
	return true
}

// bodilessStaticCall reports whether the instruction is a static call of a function that the program has no body of.
func (s *state) bodilessStaticCall(u *sg.Instr) bool {
	c := u.Callee
	return s.eng.prog.ClosureEnvs(s.fn) && c != nil && c.Kind == ir.CalleeStatic && s.eng.prog.ByID[string(c.Func)] == nil
}

// noteWrite records that the instruction being transferred writes (or tries to write) the element e at path of the cell of
// the root. A writer that is new to an element is a change: a read that left the element out for want of it has to be made
// again.
func (s *state) noteWrite(r Root, path string, e Elem) {
	o := s.order
	if o == nil {
		return
	}
	c := o.cells[r]
	if c == nil || c.any {
		return
	}
	if o.cur == nil {
		c.any, c.elems = true, nil
		return
	}
	k := elemKey{path, e}
	w := c.elems[k]
	if w == nil {
		if c.elems == nil {
			c.elems = map[elemKey]*elemWriters{}
		}
		w = &elemWriters{}
		c.elems[k] = w
	}
	if w.any {
		return
	}
	if _, ok := w.by[o.cur]; ok {
		return
	}
	s.changed = true
	if c.deferOrdered {
		clear(s.callSigs) // a call that reads the cell is not skipped for want of a new element: a writer is new
	}
	if len(w.by) >= maxCellWriters {
		w.any, w.by = true, nil
		return
	}
	if w.by == nil {
		w.by = map[*sg.Instr]struct{}{}
	}
	w.by[o.cur] = struct{}{}
}

// unseenAtRead reports whether the load being transferred cannot see the element f of a cell (readOf).
func (s *state) unseenAtRead(f found, src string) bool { return s.readOf(f, src) == readNever }

// readOf is what the load being transferred sees of the element f of a cell. It sees nothing where the cell is one that keeps its
// address, and each write of the element either cannot run before the load or is overwritten, on every way to the load, by a
// strong store (strong.go). src is the path of the cell that is read: f may be held above it (placeRead).
func (s *state) readOf(f found, src string) cellRead {
	o := s.order
	if o == nil || o.readAt == nil {
		return readSeen
	}
	c := o.cells[f.Cell.Root]
	if c == nil || c.any {
		return readSeen
	}
	w := c.elems[elemKey{f.Cell.Path, f.Orig}]
	if w == nil || w.any {
		return readSeen
	}
	if c.deferOrdered {
		return s.readInDeferOrder(f, w)
	}
	path := placeRead(src, f.Cell.Path, s.isGo)
	if c.escaped != nil {
		if s.escapedOverwritten(c, path, w) {
			return readNever
		}
		return readSeen
	}
	read := readNever
	for in := range w.by {
		if in == o.readAt {
			return readSeen // the read is the write too (a field that is a source: fieldSources)
		}
		if isDeferred(o.readAt) {
			if read = max(read, s.seenWhenLeft(c, path, in, o.readAt)); read == readSeen {
				return readSeen
			}
			continue
		}
		if !s.canRunBefore(in, o.readAt) {
			continue
		}
		if s.overwritten(c, path, in, o.readAt) {
			continue
		}
		return readSeen
	}
	return read
}

// isDeferred reports whether the instruction is the call of a `defer` statement (Go). Its summary is applied where the
// statement is, but it runs when the function is left, so what it reads from a cell its closure captured is read then
// (deferexit.go). The arguments of the call are evaluated at the statement and are not read this way.
func isDeferred(in *sg.Instr) bool {
	return in.Op == ir.OpCall && in.IR != nil && in.IR.Defer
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
