package graphdb

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The calls of a function of std without a body, whose body calls code of the program, are told by the types in the name of the callee
// (`<Result<T, E> as FromResidual<..>>::from_residual`, `std::mem::drop::<T>`): the call names the instance, and the impl that std's code
// reaches is looked for by the same name. Each of rust*Implicit* functions answers for one kind of call, and says ok only when the call is of
// its kind.

// rustCallOf gives the name of the function that a call of Rust code names and the program it is in, or false for anything else.
func rustCallOf(in *sg.Instr) (id string, prog *sg.Program, ok bool) {
	c := in.Callee
	if c == nil || c.Kind != ir.CalleeStatic || in.StaticID == "" || in.Block == nil || in.Block.Func == nil || in.Block.Func.Prog == nil {
		return "", nil, false
	}
	id = string(in.StaticID)
	if LangOf(id) != "rust" {
		return "", nil, false
	}
	return id, in.Block.Func.Prog, true
}

// rustImplMethod gives the method `<typ as trait>::method` of the program when it has a body. When it is not there but an impl of the same type
// with its parameters is (`<W<T> as From<T>>::from` for `<W<i64> as From<i64>>`), which instance runs is not known here: the call says that it
// may reach more (unknown) and names none, as rustDefaultMethod does. ok is false when the program has neither.
func rustImplMethod(prog *sg.Program, typ, trait, method string) (ids []ir.FuncID, unknown, ok bool) {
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

// splitImplHead splits `<Self as Trait>` (the id of an impl's method without its last `::method`) at the " as " that is not inside generic arguments.
func splitImplHead(s string) (self, trait string, ok bool) {
	if !strings.HasPrefix(s, "<") || !strings.HasSuffix(s, ">") {
		return "", "", false
	}
	s = s[1 : len(s)-1]
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '<', '(', '[':
			depth++
		case '>', ')', ']':
			depth--
		case ' ':
			if depth == 0 && strings.HasPrefix(s[i:], " as ") {
				return s[:i], s[i+4:], true
			}
		}
	}
	return "", "", false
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
// is of the function `path` and has exactly one.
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

// rustStdImplicit are the kinds of call of std that call code of the program, asked in this order.
var rustStdImplicit = []func(*sg.Instr) ([]ir.FuncID, bool, bool){
	rustMemDrop,
	rustVecFromElem,
}

// What is left out, and why: `?` on a Result calls std's `from_residual`, whose body calls `<E as From<E0>>::from` of the error type that the
// function returns; the edge can be drawn from the names (`<Result<T, E> as FromResidual<Result<!, E0>>>::from_residual`), and was. It is not
// kept: a `?` whose error path the measured run did not take then has an edge that the ground truth has no line of, and the extra edges of the
// programs ratchet went up by one for it (reqhandler); a ratchet is not loosened for it. `<E as From<E0>>::from` stays without an edge from
// the `?`, and the call graph does not say it.

// Also left out: the closures that an adapter holds in its type (`<Filter<Map<Iter, {closure@f.rs:3:5: 3:8}>, ..> as Iterator>::count` runs
// them; `map` and `filter` only build the adapter), and the row of `Iterator::fold` that calls its closure with the accumulator and the
// element. Both draw an edge that was tried: at the consumer, where the measured run puts no line of the closure, so the extra edges of the
// combos ratchet went up by 20 (rust) and 16 (rust:dyn); a ratchet is not loosened for it. The closure of such a call stays without an edge
// from the consumer, and the call graph does not say it.
