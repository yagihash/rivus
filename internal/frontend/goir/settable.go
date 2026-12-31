package goir

import "go/types"

// settableSet is the struct types whose fields reflection can set, from the values that interfaces hold. A value in an
// interface is a copy that cannot be set; what a pointer or a slice of it refers to can. Nothing behind an unexported field
// can (reflect passes that on to all that is read through it), but an embedded field gives its exported fields.
type settableSet struct {
	walked  map[settableType]bool
	structs map[string]bool
}

// settableType is a type and whether a value of it is a place that reflection can set.
type settableType struct {
	t        types.Type
	settable bool
}

func newSettableSet() settableSet {
	return settableSet{walked: map[settableType]bool{}, structs: map[string]bool{}}
}

func (s *settableSet) reach(t types.Type, settable bool) {
	if t == nil || s.walked[settableType{t, settable}] {
		return
	}
	s.walked[settableType{t, settable}] = true
	switch t := t.(type) {
	case *types.Alias:
		s.reach(types.Unalias(t), settable)
	case *types.Named:
		if _, ok := t.Underlying().(*types.Struct); ok && settable {
			s.structs[typeString(t)] = true
		}
		s.reach(t.Underlying(), settable)
		for i := range t.NumMethods() {
			s.method(t.Method(i))
		}
	case *types.Interface:
		for i := range t.NumMethods() {
			s.method(t.Method(i))
		}
	case *types.Signature:
		for _, tuple := range []*types.Tuple{t.Params(), t.Results()} {
			for i := range tuple.Len() {
				s.reach(tuple.At(i).Type(), false)
			}
		}
	case *types.Pointer:
		s.reach(t.Elem(), true)
	case *types.Slice:
		s.reach(t.Elem(), true)
	case *types.Array:
		s.reach(t.Elem(), settable)
	case *types.Chan:
		s.reach(t.Elem(), false)
	case *types.Map:
		s.reach(t.Key(), false)
		s.reach(t.Elem(), false)
	case *types.Struct:
		for i := range t.NumFields() {
			if f := t.Field(i); f.Exported() || f.Embedded() {
				s.reach(f.Type(), settable)
			}
		}
	}
}

// method reaches what a method that reflection can call takes and gives back (reachSet.method).
func (s *settableSet) method(m *types.Func) {
	if m.Exported() && m.Signature().TypeParams().Len() == 0 {
		s.reach(m.Type(), false)
	}
}
