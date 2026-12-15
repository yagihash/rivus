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

// What is left out, and why (1): a program that says `#[global_allocator]` runs that allocator's `alloc` and `dealloc` at every allocation of every
// std function (Box::new, Vec::push, the drop of a Box...), and the call that allocates is not told by its name or its type, so there is no
// call to draw an edge from without marking every call of std; the call graph does not say it.
//
// What is left out, and why (2): `drop(e)` of a value whose type has no `Drop` of its own but holds fields that have (an enum of the crate whose
// variants hold a `D` with `impl Drop`). The call is `std::mem::drop::<E>`, a generic function of std whose body is not here, and rustMemDrop
// asks for `<E as Drop>::drop` only, so the edge to `<D as Drop>::drop` through E's variants is not drawn (the row `drop` of
// `items-enumerations-enumeration--drop-fields` stays implicit_no_edge). The drop at the end of a scope is drawn, by the lowering's `drop_glue`
// (extractor/rust/src/lower.rs), which has the type and the variants the value may hold there (`dropvariant`). Here only the name of the type
// is known, not its fields, and drawing the edges of every variant would add edges the run does not take (the combos ratchet counts them).
