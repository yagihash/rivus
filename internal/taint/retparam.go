package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// paramResultAliases are the aliasRet entries of a Go function whose first result is a parameter or the receiver itself
// (`return b`, as a builder does): a write through what the caller got is a write to what it passed. only says that the result is
// never anything else (nil holds nothing to write to), so the caller does not give it an object of its own as well: a chain of
// such calls would otherwise hold one more object at each step, each compared with all the others.
//
// The values returned are read through the phis, so that "the argument or a new object" says the argument. A leaf that is a
// call of a function that hands back its argument or something else says its arguments as well; what else holds the places of a
// parameter (the result of append, of a model's row that hands back storage) is not "the parameter itself".
func (s *state) paramResultAliases() (out []AliasOut, only bool) {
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
					if i, ok := s.paramRoot[own(p)]; ok && p.Kind == sg.KParam {
						out = append(out, AliasOut{Kind: aliasRet, Param: i})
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
			mine = append(mine, AliasOut{Kind: aliasRet, Param: p})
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
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != sg.OpReturn || len(in.Args) == 0 {
				continue
			}
			if r := in.Args[0]; !pointerLike(r) || r.Class == ir.ClassFunc {
				return nil, false // (a function value: what it is is followed by its cells, funccells.go)
			}
			leaf(in.Args[0])
		}
	}
	return out, only && len(out) > 0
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
