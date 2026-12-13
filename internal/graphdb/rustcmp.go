package graphdb

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// rustDefaultMethods are the methods of a comparison trait that a type gets from the trait's own body when it writes (or derives) only
// the required one: `a != b` calls `PartialEq::ne`, `a > b` calls `PartialOrd::gt`, and those bodies, in std, call `eq` and
// `partial_cmp` of the same impl. The call graph has no body for them, so the call of the default method is where the edge to the impl
// of the project is drawn (as for the methods that the Go extractor says a function of the standard library calls).
var rustDefaultMethods = map[string]string{
	"std::cmp::PartialEq>::ne":  "std::cmp::PartialEq>::eq",
	"std::cmp::PartialOrd>::lt": "std::cmp::PartialOrd>::partial_cmp",
	"std::cmp::PartialOrd>::le": "std::cmp::PartialOrd>::partial_cmp",
	"std::cmp::PartialOrd>::gt": "std::cmp::PartialOrd>::partial_cmp",
	"std::cmp::PartialOrd>::ge": "std::cmp::PartialOrd>::partial_cmp",
}

// rustDefaultMethod gives the required method that a default method of `PartialEq` or `PartialOrd` calls, for a call that names the
// impl of a type (`<crate::T as std::cmp::PartialEq>::ne`) whose default body is the one that runs (the impl does not write the method:
// the function has no body) and whose required method is a function of the program. It says nothing for a call that does not name an
// impl (through a type parameter: the candidates are the extractor's), and for a type of a crate whose body is not read.
func rustDefaultMethod(in *sg.Instr) (ids []ir.FuncID, unknown, ok bool) {
	c := in.Callee
	if c == nil || c.Kind != ir.CalleeStatic || in.StaticID == "" || in.Block == nil || in.Block.Func == nil || in.Block.Func.Prog == nil {
		return nil, false, false
	}
	id := string(in.StaticID)
	if LangOf(id) != "rust" || !strings.HasPrefix(id, "<") {
		return nil, false, false
	}
	prog := in.Block.Func.Prog
	if f := prog.ByID[id]; f != nil && len(f.Blocks) > 0 {
		return nil, false, false // the impl writes the method itself
	}
	for def, req := range rustDefaultMethods {
		if !strings.HasSuffix(id, " as "+def) {
			continue
		}
		to := strings.TrimSuffix(id, def) + req
		if f := prog.ByID[to]; f != nil && len(f.Blocks) > 0 {
			return []ir.FuncID{ir.FuncID(to)}, false, true
		}
		// the call names the instance (`<W<i64> as PartialEq>::ne`) and the impl is written for the type with its parameters
		// (`<W<T> as PartialEq>::eq`): the impls of the same type whose required method has a body
		head, _, _ := strings.Cut(strings.TrimPrefix(id, "<"), " as ")
		head, _, _ = strings.Cut(head, "<")
		want := " as " + req
		var out []ir.FuncID
		for k, f := range prog.ByID {
			if len(f.Blocks) == 0 || !strings.HasSuffix(k, want) || !strings.HasPrefix(k, "<"+head) {
				continue
			}
			if rest := k[1+len(head):]; strings.HasPrefix(rest, "<") || strings.HasPrefix(rest, " as ") {
				out = append(out, ir.FuncID(k))
			}
		}
		// The id of a type does not tell two types of one name apart (a type written inside a function, in two functions), so the
		// impl is the one only when it is the only one with that head; with more, the call says it may reach more (unknown) and
		// names none, rather than drawing an edge to an impl that may not run
		switch len(out) {
		case 0:
			return nil, false, false
		case 1:
			return out, false, true
		}
		return nil, true, true
	}
	return nil, false, false
}
