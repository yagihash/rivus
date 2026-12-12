package taint

import (
	"strconv"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A variable that an `async` block captures by reference (Rust) is a cell that keeps its address (cellorder.go) when the
// address goes only into the upvar field of the coroutine that the extractor makes at the block:
//
//   - the extractor runs the body of the coroutine at the place where the coroutine is made (as if it were polled at
//     once), so the call of the body is where the block reads and writes the variable: `let fut = async { x.clone() };
//     r = block_on(fut); x = w; sink(r)` reads x at that call, and `x = w` runs after it;
//   - Rust does not let the function write a variable while a future that borrows it lives, so the real poll cannot see a
//     write that this function makes after the call of the body either.
//
// The call of the body is then the read of the cell (callAt, as the call of a closure is: cellclosure.go).

// coroutineField reports whether the instruction is the store of the address x into an upvar of a coroutine whose body is
// in the program (the field is named for the body: `<body>.<n>`, lower.rs coroutine_field).
func (s *state) coroutineField(u *sg.Instr, x *sg.Value) bool {
	if u.Op != ir.OpFieldStore || u.IR == nil || len(u.Args) != 2 || u.Args[1] != x || u.Args[0] == x {
		return false
	}
	if s.coroutineBody(u.IR.Field) == "" {
		return false
	}
	// a closure's environment is named the same way (closure_field) and its alloc says its function
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.OpAlloc && len(in.Dsts) == 1 && in.Dsts[0] == u.Args[0] {
				return in.IR != nil && in.IR.Func == ""
			}
		}
	}
	return false
}

// coroutineBody is the ID of the body of the coroutine that the upvar field names, or "".
func (s *state) coroutineBody(field string) string {
	i := strings.LastIndexByte(field, '.')
	if i <= 0 {
		return ""
	}
	if _, err := strconv.Atoi(field[i+1:]); err != nil {
		return ""
	}
	if s.eng.prog.ByID[field[:i]] == nil {
		return ""
	}
	return field[:i]
}

// coroutineBodyCall reports whether the call runs the body of a coroutine that this function makes.
func (s *state) coroutineBodyCall(in *sg.Instr) bool {
	if in.Op != ir.OpCall || in.Callee == nil || in.Callee.Kind != ir.CalleeStatic || in.Callee.Func == "" {
		return false
	}
	o := s.order
	if o.bodies == nil {
		o.bodies = map[string]bool{}
		for _, b := range s.fn.Blocks {
			for _, x := range b.Instrs {
				if x.Op == ir.OpFieldStore && x.IR != nil {
					if id := s.coroutineBody(x.IR.Field); id != "" {
						o.bodies[id] = true
					}
				}
			}
		}
	}
	return o.bodies[string(in.Callee.Func)]
}
