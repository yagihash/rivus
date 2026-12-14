package graphdb

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// rustMemDrop is `drop(x)` (`std::mem::drop::<T>`): std's function takes the value and ends its life, which runs `<T as Drop>::drop`.
func rustMemDrop(in *sg.Instr) (ids []ir.FuncID, unknown, ok bool) {
	id, prog, ok := rustCallOf(in)
	if !ok {
		return nil, false, false
	}
	typ, ok := rustFnTypeArg(id, "std::mem::drop")
	if !ok {
		return nil, false, false
	}
	return rustImplMethod(prog, typ, "std::ops::Drop", "drop")
}

// What is left out, and why: a program that says `#[global_allocator]` runs that allocator's `alloc` and `dealloc` at every allocation of every
// std function (Box::new, Vec::push, the drop of a Box...), and the call that allocates is not told by its name or its type, so there is no
// call to draw an edge from without marking every call of std; the call graph does not say it.
