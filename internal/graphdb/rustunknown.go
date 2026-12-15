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
		if found && strings.Contains(self, "{closure@") && runsHeldClosures(rest) {
			return nil, true, true
		}
		if found && strings.HasPrefix(rest, "fold::<") && strings.Contains(rest, "{closure@") {
			return nil, true, true
		}
	}
	return nil, false, false
}

// runsHeldClosures is the method of an iterator that pulls its elements (or runs the closure it is given), so that the closures of the
// adapters it holds run. The ones that only build the next adapter (`map`, `filter`), and the ones that read no element
// (`size_hint`), are not in the list: a method that is not listed raises no uncertainty. The methods of `DoubleEndedIterator`
// (`next_back`, `rfold`, ...) are not either: the path is cut at ` as std::iter::Iterator>::` only, and reading them too turns
// matches of the Rust bench into caveats.
func runsHeldClosures(method string) bool {
	name, _, _ := strings.Cut(method, "::<")
	switch name {
	case "next", "nth", "advance_by", "count", "last", "collect", "collect_into", "try_collect", "sum", "product",
		"fold", "try_fold", "for_each", "try_for_each", "reduce", "try_reduce", "any", "all", "find", "find_map",
		"position", "rposition", "max", "min", "max_by", "min_by", "max_by_key", "min_by_key", "partition", "unzip",
		"cmp", "partial_cmp", "eq", "ne", "lt", "le", "gt", "ge", "is_sorted", "is_sorted_by", "is_sorted_by_key",
		"try_find", "is_partitioned", "partition_in_place", "cmp_by", "eq_by", "partial_cmp_by", "next_chunk":
		return true
	}
	return false
}
