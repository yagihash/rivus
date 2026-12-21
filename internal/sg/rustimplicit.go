package sg

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
)

// The calls of a function of std without a body, whose body calls code of the program, are told by the types in the name of the callee
// (`<Result<T, E> as FromResidual<..>>::from_residual`, `std::mem::drop::<T>`): the call names the instance, and the impl that std's code
// reaches is looked for by the same name. The models say which functions of std do (the rows of runs: type_impl, converts_error,
// held_closures and given_closures); the functions below derive the impl, or the uncertainty, from the names, and each says ok only when the
// call is of its kind.
//
// What is left out, and why (1): a program that says `#[global_allocator]` runs that allocator's `alloc` and `dealloc` at every allocation of
// every std function (Box::new, Vec::push, the drop of a Box...), and the call that allocates is not told by its name or its type, so there is
// no call to draw an edge from without marking every call of std; the call graph does not say it.
//
// What is left out, and why (2): `drop(e)` of a value whose type has no `Drop` of its own but holds fields that have (an enum of the crate
// whose variants hold a `D` with `impl Drop`). The call is `std::mem::drop::<E>`, a generic function of std whose body is not here, and
// RustTypeImplRun asks for `<E as Drop>::drop` only, so the edge to `<D as Drop>::drop` through E's variants is not drawn (the row `drop` of
// `items-enumerations-enumeration--drop-fields` stays implicit_no_edge). The drop at the end of a scope is drawn, by the lowering's
// `drop_glue` (extractor/rust/src/lower.rs), which has the type and the variants the value may hold there (`dropvariant`). Here only the
// name of the type is known, not its fields, and drawing the edges of every variant would add edges the run does not take (the combos
// ratchet counts them).
//
// What is left out, and why (3): the edges of `?` and of the closures that an adapter holds. `?` on a Result calls std's `from_residual`,
// whose body calls `<E as From<E0>>::from`, and an adapter's consumer (`count`) or `fold` runs the closures of the adapters. Both edges were
// drawn and tried: a `?` whose error path the measured run did not take has an edge that the ground truth has no line of, and the edge at
// the consumer is where the measured run puts no line of the closure, so the extra edges of the programs and of the combos ratchets go up,
// and a ratchet is not loosened for it. RustErrorConversionRun and RustClosureRun say that the call may reach more (unknown, no callee),
// so that the call graph does not leave the call out in silence: the line of `implicit_callee_unknown` stands at the call.

// rustCallOf gives the name of the function that a call of Rust code names and the program it is in, or false for anything else.
func rustCallOf(in *Instr) (id string, prog *Program, ok bool) {
	c := in.Callee
	if c == nil || c.Kind != ir.CalleeStatic || in.StaticID == "" || in.Block == nil || in.Block.Func == nil || in.Block.Func.Prog == nil {
		return "", nil, false
	}
	id = string(in.StaticID)
	if ir.LangOf(in.StaticID) != ir.LangRust {
		return "", nil, false
	}
	return id, in.Block.Func.Prog, true
}

// rustImplMethod gives the method `<typ as trait>::method` of the program when it has a body. When it is not there but an impl of the same type
// with its parameters is (`<W<T> as From<T>>::from` for `<W<i64> as From<i64>>`), which instance runs is not known here: the call says that it
// may reach more (unknown) and names none. ok is false when the program has neither.
func rustImplMethod(prog *Program, typ, trait, method string) (ids []ir.FuncID, unknown, ok bool) {
	want := "<" + typ + " as " + trait + ">::" + method
	if f := prog.ByID[want]; f != nil && len(f.Blocks) > 0 {
		return []ir.FuncID{ir.FuncID(want)}, false, true
	}
	head := typeHead(typ)
	for k, f := range prog.ByID {
		if len(f.Blocks) == 0 || !strings.HasPrefix(k, "<"+head+"<") || !strings.HasSuffix(k, ">::"+method) {
			continue
		}
		if strings.Contains(k, " as "+typeHead(trait)+"<") || strings.Contains(k, " as "+trait+">") {
			return nil, true, true
		}
	}
	return nil, false, false
}

// typeHead is the path of a type without its generic arguments (`a::W<T>` is `a::W`).
func typeHead(t string) string {
	if i := strings.IndexByte(t, '<'); i >= 0 {
		return t[:i]
	}
	return t
}

// typeArgs are the generic arguments of a type written `Head<A, B>`, split at the commas that are not inside brackets. Nothing for a type with none.
func typeArgs(t string) []string {
	i := strings.IndexByte(t, '<')
	if i < 0 || !strings.HasSuffix(t, ">") {
		return nil
	}
	s := t[i+1 : len(t)-1]
	var out []string
	depth, start := 0, 0
	for j := 0; j < len(s); j++ {
		switch s[j] {
		case '<', '(', '[':
			depth++
		case '>', ')', ']':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, strings.TrimSpace(s[start:j]))
				start = j + 1
			}
		}
	}
	return append(out, strings.TrimSpace(s[start:]))
}

// rustFnTypeArg is the type argument of the generic function `path::<T>` that a call names (`std::mem::drop::<a::D>` is `a::D`), when the id
// is of the function `path` and has exactly one. It wants `::<` right after the path, so that `from_elem` does not take `from_elem_global`.
func rustFnTypeArg(id, path string) (string, bool) {
	if !strings.HasPrefix(id, path+"::<") {
		return "", false
	}
	args := typeArgs(id[len(path)+2:])
	if len(args) != 1 {
		return "", false
	}
	return args[0], true
}

// RustTypeImplRun is a call of the generic function `path::<T>` of std (`std::mem::drop::<T>`, `std::vec::from_elem::<T>`) whose body calls
// `<T as trait>::method` of the program: the impl, or unknown when the program has it only written for the type's parameters.
func RustTypeImplRun(in *Instr, path, trait, method string) (ids []ir.FuncID, unknown, ok bool) {
	id, prog, ok := rustCallOf(in)
	if !ok {
		return nil, false, false
	}
	typ, ok := rustFnTypeArg(id, path)
	if !ok {
		return nil, false, false
	}
	return rustImplMethod(prog, typ, trait, method)
}

// RustErrorConversionRun is `?` on a Result: std's `<Result<T, E> as residual<Result<!, E0>>>::m` (`FromResidual::from_residual`) converts
// the error with `<E as trait<E0>>::method` (`From::from`) of the error type E that the function returns, from the error type E0 of the
// Result that `?` read. The call names both. It is of this kind when the program has that impl (the identity conversion, E is E0, and the
// std ones have no body in the program); the call then says that it may reach more.
func RustErrorConversionRun(in *Instr, residual, residualMethod, trait, method string) (ids []ir.FuncID, unknown, ok bool) {
	id, prog, ok := rustCallOf(in)
	if !ok {
		return nil, false, false
	}
	self, rest, found := strings.Cut(strings.TrimPrefix(id, "<"), " as "+residual+"<")
	if !found || !strings.HasPrefix(id, "<") || !strings.HasSuffix(rest, ">>::"+residualMethod) {
		return nil, false, false
	}
	res := strings.TrimSuffix(rest, ">>::"+residualMethod)
	if !strings.HasPrefix(self, "std::result::Result<") || !strings.HasPrefix(res, "std::result::Result<!, ") {
		return nil, false, false
	}
	sa := typeArgs(self)
	ra := typeArgs(res)
	if len(sa) != 2 || len(ra) != 2 || sa[1] == ra[1] {
		return nil, false, false
	}
	if _, _, ok := rustImplMethod(prog, sa[1], trait+"<"+ra[1]+">", method); !ok {
		return nil, false, false
	}
	return nil, true, true
}

// RustClosureRun is a call of a method of the trait (`std::iter::Iterator`) that runs closures, which the call does not say the function of,
// so that it may reach more. With given false the closures are those that the iterator holds in its type (the adapters `map` and `filter`
// only hold them: `<Filter<Map<Iter, {closure@f.rs:3:5: 3:8}>, ..> as Iterator>::count` runs them) and methods are the ones that pull
// elements; with given true the closure is the one that the call is given (`fold::<B, {closure@..}>`). A method that is not listed raises
// no uncertainty, and the path is cut at ` as <trait>>::` only, so the methods of other traits (`DoubleEndedIterator::next_back`) are not read.
func RustClosureRun(in *Instr, trait string, methods []string, given bool) (ids []ir.FuncID, unknown, ok bool) {
	id, _, ok := rustCallOf(in)
	if !ok || !strings.HasPrefix(id, "<") {
		return nil, false, false
	}
	self, rest, found := strings.Cut(id[1:], " as "+trait+">::")
	if !found {
		return nil, false, false
	}
	name, args, _ := strings.Cut(rest, "::<")
	listed := false
	for _, m := range methods {
		listed = listed || m == name
	}
	if !listed {
		return nil, false, false
	}
	if given {
		return nil, strings.Contains(args, "{closure@"), strings.Contains(args, "{closure@")
	}
	has := strings.Contains(self, "{closure@")
	return nil, has, has
}
