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
//   - any call that is given the coroutine (the poll of its body, `block_on(fut)`) reads the cell where the call is: the
//     summary of a call is read through the coroutine to the variable, and it must not see a write that comes after it;
//   - the extractor runs the body of the coroutine at the place where the coroutine is made (as if it were polled at
//     once), so the call of the body is where the block reads and writes the variable: `let fut = async { x.clone() };
//     r = block_on(fut); x = w; sink(r)` reads x at that call, and `x = w` runs after it;
//   - Rust does not let the function write a variable while a future that borrows it lives, so the real poll cannot see a
//     write that this function makes after the call of the body either.
//
// The call is then the read of the cell (callAt, as the call of a closure is: cellclosure.go).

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

// coroutineHolders are the allocs that the extractor makes around a coroutine to run its body (lower.rs): the coroutine,
// the cell that holds it, and the `Pin` that holds the cell. What a write to the variable that the coroutine captured by
// reference puts there is the same element as in the variable, found at these allocs when a summary reads through the
// coroutine, so they are ordered as the variable is (they are given to a call, which addressStays does not allow).
func (s *state) coroutineHolders() map[*sg.Value]bool {
	var out map[*sg.Value]bool
	add := func(v *sg.Value) {
		if out == nil {
			out = map[*sg.Value]bool{}
		}
		out[v] = true
	}
	var cor, cell = map[*sg.Value]bool{}, map[*sg.Value]bool{}
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.OpFieldStore && in.IR != nil && len(in.Args) == 2 && s.coroutineBody(in.IR.Field) != "" && s.plainAlloc(in.Args[0]) {
				cor[in.Args[0]] = true
				add(in.Args[0])
			}
		}
	}
	if out == nil {
		return nil
	}
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.OpStore && len(in.Args) == 2 && cor[in.Args[1]] {
				cell[in.Args[0]] = true
				add(in.Args[0])
			}
		}
	}
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.OpFieldStore && in.IR != nil && in.IR.Field == "pointer" && len(in.Args) == 2 && cell[in.Args[1]] {
				add(in.Args[0])
			}
		}
	}
	return out
}

// plainAlloc reports whether v is made by an alloc that does not say a function (not a closure's environment).
func (s *state) plainAlloc(v *sg.Value) bool {
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.OpAlloc && len(in.Dsts) == 1 && in.Dsts[0] == v {
				return in.IR != nil && in.IR.Func == ""
			}
		}
	}
	return false
}
