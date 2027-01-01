package goir

import "go/types"

// noInterface says whether no interface value can be in a value of type t, or below it by any number of pointers, fields and
// elements. A function value counts as none: what a closure holds is reached by the steps of its captured variables only
// ("cap:"), which the core tells from the path.
func noInterface(t types.Type, seen map[types.Type]bool) bool {
	if seen[t] {
		return true // what else the type holds is looked at where it was met first
	}
	seen[t] = true
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Kind() != types.UnsafePointer
	case *types.Signature:
		return true
	case *types.Pointer:
		return noInterface(u.Elem(), seen)
	case *types.Slice:
		return noInterface(u.Elem(), seen)
	case *types.Array:
		return noInterface(u.Elem(), seen)
	case *types.Chan:
		return noInterface(u.Elem(), seen)
	case *types.Map:
		return noInterface(u.Key(), seen) && noInterface(u.Elem(), seen)
	case *types.Struct:
		for i := 0; i < u.NumFields(); i++ {
			if !noInterface(u.Field(i).Type(), seen) {
				return false
			}
		}
		return true
	}
	return false // an interface, a type parameter
}
