package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// Deferred calls (Go) run in the reverse of the order their `defer` statements ran. So a deferred closure does not see what
// a call deferred before it writes to a variable: that call runs after it. The write is recorded at the `defer` statement
// of the writer, and the read is made at the one of the reader, which is left without it where every writer of the element
// is a deferred call whose statement cannot run after the reader's (in a loop, it can).
//
// This is for a variable that its closures write, which is no cell of cellorder.go otherwise: its address goes only to
// loads, stores and closures that load and store through it and are only called here (not in a goroutine). Nothing but the
// order of the deferred calls is looked at: every other read sees every write.

// addDeferOrderedCells adds the cells of those variables, in a function with two `defer` statements or more.
func (s *state) addDeferOrderedCells(cells map[Root]*cellWrites) map[Root]*cellWrites {
	if !s.isGo {
		return cells
	}
	var captured []*sg.Value
	deferred := 0
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			switch {
			case in.Op == ir.OpMakeClosure:
				captured = append(captured, in.Args...)
			case isDeferred(in):
				deferred++
			}
		}
	}
	if deferred < 2 {
		return cells
	}
	for _, v := range captured {
		if v.Instr == nil || v.Instr.Op != ir.OpAlloc || cells[own(v)] != nil || !s.addressStaysIn(v, true) {
			continue
		}
		if cells == nil {
			cells = map[Root]*cellWrites{}
		}
		cells[own(v)] = &cellWrites{deferOrdered: true}
	}
	return cells
}

// readInDeferOrder is readOf for such a cell. An element below a pointer is always seen: what is pointed to may
// be shared with code that reads or writes it at another time.
func (s *state) readInDeferOrder(f found, w *elemWriters) cellRead {
	d := s.order.readAt
	if !isDeferred(d) || strings.Contains(f.Cell.Path, "*") {
		return readSeen
	}
	for in := range w.by {
		if !isDeferred(in) || s.canRunBefore(d, in) {
			return readSeen
		}
	}
	return readNever
}
