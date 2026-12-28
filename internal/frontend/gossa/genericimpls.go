package gossa

import (
	"go/types"
	"maps"
	"slices"

	"golang.org/x/tools/go/ssa"
)

// methodsOfTypes are the methods that match finds on the types that the packages of the code under analysis declare:
// on each type as it is declared and on its pointer, and for a generic type that has a method of the name also on each
// instance of it that the program uses, whose method set can fit where the declared one does not (Get(T) T). With
// aliases, the types that the packages name by an alias are asked too, which can be types of a dependency.
func (p *Program) methodsOfTypes(method string, aliases bool, match func(cand types.Type) *types.Func) []*types.Func {
	var out []*types.Func
	for _, op := range p.OwnPkgs {
		scope := op.Pkg.Scope()
		for _, name := range scope.Names() {
			tn, ok := scope.Lookup(name).(*types.TypeName)
			if !ok || tn.IsAlias() && !aliases || types.IsInterface(tn.Type()) {
				continue
			}
			cands := []types.Type{tn.Type()}
			if named, ok := tn.Type().(*types.Named); ok && named.TypeParams().Len() > 0 && hasMethod(named, method) {
				cands = slices.AppendSeq(cands, maps.Values(p.instances[named.Obj()]))
			}
			for _, t := range cands {
				for _, cand := range []types.Type{t, types.NewPointer(t)} {
					if fn := match(cand); fn != nil {
						out = append(out, fn)
					}
				}
			}
		}
	}
	return out
}

func hasMethod(t types.Type, name string) bool {
	set := types.NewMethodSet(types.NewPointer(t))
	for i := range set.Len() {
		if set.At(i).Obj().Name() == name {
			return true
		}
	}
	return false
}

// addInstance records the receiver of fn when it is an instance of a generic type. Load gives it every function, while
// the bodies, which are what refers to most instances, are still there: they are let go of as they are converted.
func (p *Program) addInstance(fn *ssa.Function) {
	recv := fn.Signature.Recv()
	if recv == nil {
		return
	}
	t := types.Unalias(recv.Type())
	if ptr, ok := t.(*types.Pointer); ok {
		t = types.Unalias(ptr.Elem())
	}
	named, ok := t.(*types.Named)
	if !ok || named.TypeArgs().Len() == 0 {
		return
	}
	if p.instances == nil {
		p.instances = map[*types.TypeName]map[string]types.Type{}
	}
	if p.instances[named.Obj()] == nil {
		p.instances[named.Obj()] = map[string]types.Type{}
	}
	p.instances[named.Obj()][types.TypeString(named, nil)] = named
}

// genericImplementers are the concrete methods of the packages of the code under analysis that implement the method of
// the generic interface for some type arguments. The arguments are those that each type's own methods ask for.
func (p *Program) genericImplementers(generic *types.Named, method string) []*types.Func {
	iface, ok := generic.Underlying().(*types.Interface)
	if !ok {
		return nil
	}
	return p.methodsOfTypes(method, false, func(cand types.Type) *types.Func {
		return implementsInstance(cand, generic, iface, method)
	})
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
