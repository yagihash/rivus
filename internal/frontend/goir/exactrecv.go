package goir

import (
	"go/types"

	"golang.org/x/tools/go/ssa"
)

// exactCallee is, for a call through an interface of the lifted SSA, the one method it reaches when the receiver was made
// in the function from a value of one concrete type (a literal, &T{}, a conversion of a value of a concrete type, also
// through a conversion or an assertion to another interface): the interface value holds that type whatever the rest of
// the program does. Nil when that is not known by the shape of the function: the receiver is a parameter, was loaded
// from a field, an element or a variable that a closure or a pointer can change (lifting keeps those in memory), came
// out of a call, or joins values of more than one type (φ).
// A receiver that was loaded from a field (a decorator's `next`) is not followed on purpose: what the field holds is what was
// stored into it elsewhere, and the instances that one allocation makes are not told apart (the same decorator built from a
// file, a net and a db plugin by the same factory call), so the types stored are all the call graph lists already and
// narrowing by them removes nothing; telling the instances apart is a matter of context, not of the type.
// The call graph must list the method among the callees (graph): otherwise the answer is nil, and the call keeps what
// the graph says. That only one implementation exists in the program is not enough (a closed world): it is not asked.
func exactCallee(prog *ssa.Program, ci ssa.CallInstruction, graph []*ssa.Function) *ssa.Function {
	cc := ci.Common()
	if !cc.IsInvoke() {
		return nil
	}
	t := exactType(cc.Value, map[*ssa.Phi]*phiType{})
	if t == nil || t == loopBack {
		return nil
	}
	sel := prog.MethodSets.MethodSet(t).Lookup(cc.Method.Pkg(), cc.Method.Name())
	if sel == nil {
		return nil
	}
	m := prog.MethodValue(sel)
	for _, g := range graph {
		if g == m {
			return m
		}
	}
	return nil
}

// exactType is the concrete type that the interface value v holds, when every value that can reach v in the function is
// a conversion of a value of that type to an interface; nil otherwise. phis holds, for a φ, nil while it is being asked
// (a loop back to it adds no value of its own) and then its answer.
func exactType(v ssa.Value, phis map[*ssa.Phi]*phiType) types.Type {
	switch v := v.(type) {
	case *ssa.MakeInterface:
		t := v.X.Type()
		if types.IsInterface(t) {
			return nil
		}
		if _, ok := types.Unalias(t).(*types.TypeParam); ok {
			return nil
		}
		return t
	case *ssa.ChangeInterface:
		return exactType(v.X, phis)
	case *ssa.TypeAssert:
		// an assertion to an interface keeps the type of the value (or gives nil, whose call reaches no method)
		if !v.CommaOk && types.IsInterface(v.AssertedType) {
			return exactType(v.X, phis)
		}
	case *ssa.Extract:
		// the value of `s, ok := x.(I)`
		if a, ok := v.Tuple.(*ssa.TypeAssert); ok && v.Index == 0 && types.IsInterface(a.AssertedType) {
			return exactType(a.X, phis)
		}
	case *ssa.Phi:
		if r, ok := phis[v]; ok {
			if r == nil {
				return loopBack
			}
			return r.t
		}
		phis[v] = nil
		var out types.Type
		for _, e := range v.Edges {
			t := exactType(e, phis)
			if t == loopBack {
				continue
			}
			if t == nil || (out != nil && !types.Identical(out, t)) {
				out = nil
				break
			}
			out = t
		}
		phis[v] = &phiType{out}
		return out
	}
	return nil
}

// phiType is the answer of exactType for a φ.
type phiType struct{ t types.Type }

// loopBack is what exactType answers for a φ that is being asked: the caller skips the edge.
var loopBack types.Type = types.NewTuple()

// exact says that every lifted function of the name says the call is exact, with the same one callee.
func (c *conv) exact(ci ssa.CallInstruction) bool {
	l, ok := c.liftedCall[ci]
	if !ok || len(l) == 0 {
		return false
	}
	for _, lc := range l {
		if !lc.exact || len(lc.cands) != 1 || lc.cands[0] != l[0].cands[0] {
			return false
		}
	}
	return true
}
