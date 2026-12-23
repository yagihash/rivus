package gossa

import (
	"go/types"
	"sort"
)

// genericImplementers are the concrete methods of the packages of the code under analysis that implement the method of
// the generic interface for some type arguments. The arguments are those that each type's own methods ask for.
func (p *Program) genericImplementers(generic *types.Named, method string) []string {
	iface, ok := generic.Underlying().(*types.Interface)
	if !ok {
		return nil
	}
	found := map[string]bool{}
	for _, op := range p.OwnPkgs {
		scope := op.Pkg.Scope()
		for _, name := range scope.Names() {
			tn, ok := scope.Lookup(name).(*types.TypeName)
			if !ok || tn.IsAlias() || types.IsInterface(tn.Type()) {
				continue
			}
			if named, ok := tn.Type().(*types.Named); !ok || named.TypeParams().Len() > 0 {
				continue
			}
			for _, cand := range []types.Type{tn.Type(), types.NewPointer(tn.Type())} {
				if fn := implementsInstance(cand, generic, iface, method); fn != nil {
					found[fn.FullName()] = true
				}
			}
		}
	}
	out := make([]string, 0, len(found))
	for s := range found {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

// implementsInstance is the method of cand named method when cand implements an instance of the generic interface.
func implementsInstance(cand types.Type, generic *types.Named, iface *types.Interface, method string) *types.Func {
	set := types.NewMethodSet(cand)
	tparams := generic.TypeParams()
	bound := map[*types.TypeParam]types.Type{}
	for i := 0; i < tparams.Len(); i++ {
		bound[tparams.At(i)] = nil
	}
	var target *types.Func
	for i := 0; i < iface.NumMethods(); i++ {
		m := iface.Method(i)
		sel := set.Lookup(m.Pkg(), m.Name())
		if sel == nil {
			return nil
		}
		fn, ok := sel.Obj().(*types.Func)
		if !ok || !bindTypeArgs(m.Type(), sel.Type(), bound) {
			return nil
		}
		if m.Name() == method {
			target = fn
		}
	}
	args := make([]types.Type, tparams.Len())
	for i := range args {
		if args[i] = bound[tparams.At(i)]; args[i] == nil {
			args[i] = types.Universe.Lookup("any").Type() // no method names it
		}
	}
	inst, err := types.Instantiate(nil, generic, args, false)
	if err != nil {
		return nil
	}
	if it, ok := inst.Underlying().(*types.Interface); !ok || !types.Implements(cand, it) {
		return nil
	}
	return target
}

// bindTypeArgs binds the type parameters of bound that pattern names to what t has at their places. It reports false
// where the two cannot be the same type; what it lets through, types.Implements judges.
func bindTypeArgs(pattern, t types.Type, bound map[*types.TypeParam]types.Type) bool {
	switch pt := types.Unalias(pattern).(type) {
	case *types.TypeParam:
		have, ours := bound[pt]
		if !ours {
			return true
		}
		if have == nil {
			bound[pt] = t
			return true
		}
		return types.Identical(have, t)
	case *types.Pointer:
		u, ok := types.Unalias(t).(*types.Pointer)
		return ok && bindTypeArgs(pt.Elem(), u.Elem(), bound)
	case *types.Slice:
		u, ok := types.Unalias(t).(*types.Slice)
		return ok && bindTypeArgs(pt.Elem(), u.Elem(), bound)
	case *types.Array:
		u, ok := types.Unalias(t).(*types.Array)
		return ok && bindTypeArgs(pt.Elem(), u.Elem(), bound)
	case *types.Chan:
		u, ok := types.Unalias(t).(*types.Chan)
		return ok && bindTypeArgs(pt.Elem(), u.Elem(), bound)
	case *types.Map:
		u, ok := types.Unalias(t).(*types.Map)
		return ok && bindTypeArgs(pt.Key(), u.Key(), bound) && bindTypeArgs(pt.Elem(), u.Elem(), bound)
	case *types.Signature:
		u, ok := types.Unalias(t).(*types.Signature)
		return ok && bindTuple(pt.Params(), u.Params(), bound) && bindTuple(pt.Results(), u.Results(), bound)
	case *types.Named:
		u, ok := types.Unalias(t).(*types.Named)
		if !ok || pt.TypeArgs().Len() != u.TypeArgs().Len() {
			return pt.TypeArgs().Len() == 0
		}
		for i := 0; i < pt.TypeArgs().Len(); i++ {
			if !bindTypeArgs(pt.TypeArgs().At(i), u.TypeArgs().At(i), bound) {
				return false
			}
		}
	}
	return true
}

func bindTuple(pattern, t *types.Tuple, bound map[*types.TypeParam]types.Type) bool {
	if pattern.Len() != t.Len() {
		return false
	}
	for i := 0; i < pattern.Len(); i++ {
		if !bindTypeArgs(pattern.At(i).Type(), t.At(i).Type(), bound) {
			return false
		}
	}
	return true
}
