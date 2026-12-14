package graphdb

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The calls below reach code of the program through std's body, and an edge to it was tried and not kept (it raises the extra edges of a
// ratchet that is not loosened for it). They say that they may reach more (unknown, no callee), so that the call graph does not leave the
// call out in silence: the line of `implicit_callee_unknown` stands at the call.

// rustTryFrom is `?` on a Result: std's `from_residual` converts the error with `<E as From<E0>>::from` of the error type E that the
// function returns, from the error type E0 of the Result that `?` read. The call names both
// (`<Result<T, E> as FromResidual<Result<!, E0>>>::from_residual`). It is of this kind when the program has that impl; the identity
// conversion (E is E0) and the std ones have no body in the program.
func rustTryFrom(in *sg.Instr) (ids []ir.FuncID, unknown, ok bool) {
	id, prog, ok := rustCallOf(in)
	if !ok {
		return nil, false, false
	}
	self, rest, found := strings.Cut(strings.TrimPrefix(id, "<"), " as std::ops::FromResidual<")
	if !found || !strings.HasPrefix(id, "<") || !strings.HasSuffix(rest, ">>::from_residual") {
		return nil, false, false
	}
	residual := strings.TrimSuffix(rest, ">>::from_residual")
	if !strings.HasPrefix(self, "std::result::Result<") || !strings.HasPrefix(residual, "std::result::Result<!, ") {
		return nil, false, false
	}
	sa := typeArgs(self)
	ra := typeArgs(residual)
	if len(sa) != 2 || len(ra) != 2 || sa[1] == ra[1] {
		return nil, false, false
	}
	if _, _, ok := rustImplMethod(prog, sa[1], "std::convert::From<"+ra[1]+">", "from"); !ok {
		return nil, false, false
	}
	return nil, true, true
}

// rustClosureConsumer is a call of an `Iterator` method that runs the closures that the iterator holds: the adapters (`map`, `filter`)
// only hold the closure in their type (`<Filter<Map<Iter, {closure@f.rs:3:5: 3:8}>, ..> as Iterator>::count` runs them), and `fold`
// calls its closure with the accumulator and the element. Which closure runs is told by the type, and the call does not say which
// function it is, so it says that it may reach more.
func rustClosureConsumer(in *sg.Instr) (ids []ir.FuncID, unknown, ok bool) {
	id, _, ok := rustCallOf(in)
	if !ok {
		return nil, false, false
	}
	if strings.HasPrefix(id, "<") {
		self, rest, found := strings.Cut(id[1:], " as std::iter::Iterator>::")
		if found && strings.Contains(self, "{closure@") && !isAdapterBuilder(rest) {
			return nil, true, true
		}
		if found && strings.HasPrefix(rest, "fold::<") && strings.Contains(rest, "{closure@") {
			return nil, true, true
		}
	}
	return nil, false, false
}

// isAdapterBuilder is the method of an iterator that wraps it in an adapter and runs nothing (`map`, `filter`): its receiver may hold
// closures of the adapters before it, and the call only builds the next adapter.
func isAdapterBuilder(method string) bool {
	name, _, _ := strings.Cut(method, "::<")
	switch name {
	case "map", "filter", "filter_map", "flat_map", "take_while", "skip_while", "inspect", "map_while", "scan", "peekable", "enumerate", "rev", "skip", "take", "chain", "zip", "cloned", "copied", "fuse", "by_ref", "step_by", "cycle", "flatten":
		return true
	}
	return false
}
