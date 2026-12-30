package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// paramResultAliases are the aliasRet entries of the results of a Go function that are a parameter or the receiver itself
// (`return b`, as a builder does, or `return true, r`): a write through what the caller got is a write to what it passed. only says
// that the first result is never anything else (nil holds nothing to write to), so the caller does not give it an object of its
// own as well: a chain of such calls would otherwise hold one more object at each step, each compared with all the others.
func (s *state) paramResultAliases() (out []AliasOut, only bool) {
	var returns []*sg.Instr
	results := 0
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op == sg.OpReturn {
				returns = append(returns, in)
				results = max(results, len(in.Args))
			}
		}
	}
	for i := range results {
		mine, never := s.paramResult(returns, i)
		out = append(out, mine...)
		if i == 0 {
			only = never && len(mine) > 0
		}
	}
	return out, only
}

// paramResult are the entries of paramResultAliases of the result i, and whether that result is never anything else.
//
// A result of an interface type is not the pointer itself but a value that holds it (`func given(r *R) P { return r }`): the entry
// is then an OutResult one of the result's own cell (the empty Path), which callAliases adds to ptrAlias, and only is false.
//
// The values returned are read through the phis, so that "the argument or a new object" says the argument. A leaf that is a
// call of a function that hands back its argument or something else says its arguments as well; what else holds the places of a
// parameter (the result of append, of a model's row that hands back storage) is not "the parameter itself".
func (s *state) paramResult(returns []*sg.Instr, i int) (out []AliasOut, only bool) {
	only = true
	seen := map[*sg.Value]bool{}
	var leaf func(r *sg.Value)
	leaf = func(r *sg.Value) {
		if seen[r] {
			return
		}
		seen[r] = true
		in := r.Instr
		if in != nil && in.Op == sg.OpPhi {
			for _, e := range in.Args {
				leaf(e)
			}
			return
		}
		if r.Kind == sg.KConst {
			return
		}
		// the result of a row with alias is what it is the same storage as: a write through it is one to that parameter
		if src := s.aliasRowSources(r); len(src) != 1 || src[0] != r {
			only = false
			for _, v := range src {
				for _, p := range append(s.ifaceParams(v), v) {
					if j, ok := s.paramRoot[own(p)]; ok && p.Kind == sg.KParam {
						out = append(out, AliasOut{Kind: aliasRet, Index: i, Param: j})
					}
				}
			}
			return
		}
		var mine []AliasOut
		exact := true
		for _, l := range s.locs(r) {
			p, ok := s.paramRoot[l.Root]
			if !ok || l.Path != "" {
				exact = false
				continue
			}
			mine = append(mine, AliasOut{Kind: aliasRet, Index: i, Param: p})
			// what a `kind: param` source says of the parameter is not written back to the caller's argument (summarize): the
			// result holds it itself
			if len(s.eng.sites.ByIRParam[sites.IRParam{Func: s.fn.IR.ID, Index: p}]) > 0 {
				only = false
			}
		}
		exact = exact && len(mine) > 0
		only = only && exact
		if exact || (in != nil && in.Op == ir.OpCall && in.Callee != nil && len(s.retAliasLocs(in, r).locs) > 0) {
			out = append(out, mine...)
		}
	}
	for _, in := range returns {
		if i >= len(in.Args) {
			continue
		}
		r := in.Args[i]
		if r.Class == ir.ClassInterface {
			only = false
			for _, a := range s.boxedParamAliases(r) {
				a.Index = i
				out = append(out, a)
			}
			continue
		}
		if !pointerLike(r) || r.Class == ir.ClassFunc {
			return nil, false // (a function value: what it is is followed by its cells, funccells.go)
		}
		leaf(r)
	}
	return out, only
}

// boxedParamAliases are the entries of a returned interface value that holds a pointer parameter itself (paramResultAliases).
func (s *state) boxedParamAliases(r *sg.Value) (out []AliasOut) {
	for _, l := range s.heldByIface(r) {
		if i, ok := s.paramRoot[l.Root]; ok && l.Path == "" && l.Root.V.Kind == sg.KParam && pointerLike(l.Root.V) {
			out = append(out, AliasOut{Kind: OutResult, Param: i})
		}
	}
	return out
}

// heldByIface are the places that the interface value v may hold a pointer to, as the function that returns it knows them: where
// the pointers it was made of point, what a call that handed it back said it holds, and what was stored in the local variable
// that it is read from (a named result that a deferred closure captures).
func (s *state) heldByIface(v *sg.Value) []Loc {
	if v == nil || v.Class != ir.ClassInterface {
		return nil
	}
	var out []Loc
	for _, p := range collectIfacePointers(v, map[*sg.Value]bool{}, nil) {
		switch {
		case pointerLike(p):
			out = append(out, s.locs(p)...)
		case isCallResult(p):
			own := []Loc{{own(p), ""}}
			out = append(append(out, own...), s.pointees(own)...)
		case p.Kind == sg.KResult && p.Instr != nil && p.Instr.Op == ir.OpLoad && isAlloc(p.Instr.Args[0]):
			out = append(out, s.pointees(s.locs(p.Instr.Args[0]))...)
		}
	}
	return out
}

// inSameCycle says whether fn calls the function being analysed back.
func (s *state) inSameCycle(fn *sg.Func) bool {
	c := s.eng.recursive[s.fn]
	return c != 0 && c == s.eng.recursive[fn]
}

// resultIsArgument says whether the first result of the call is nothing but arguments of it (retAliasLocs), so that it has no
// object of its own for what the summary says of the result. A call that a row describes (cc.rd) puts the result elsewhere.
func (s *state) resultIsArgument(cc *callCtx, sum *Summary) bool {
	return sum.ResultIsParam && cc.rd == nil && len(cc.in.Dsts) > 0 && s.retAliasLocs(cc.in, cc.in.Dsts[0]).args != nil
}

// boxedPlaces are the places of the object that the interface value v holds, where the callee takes the pointer itself (a call
// through an interface with one implementation): below the "/*" that the value keeps it at (a parameter), and where the pointers
// that the value was made of point.
func (s *state) boxedPlaces(v *sg.Value) []Loc {
	return append(suffix(s.locs(v), "*"), s.ifaceTargets(v, "")...)
}

// inGlobalPointer says that the place is in what a package variable points to. A result is not said to be it: every function
// that reads the variable would then see the writes through every such result.
func inGlobalPointer(l Loc) bool {
	return l.Root.V != nil && l.Root.V.Kind == sg.KGlobal && strings.Contains(l.Path, "*")
}
