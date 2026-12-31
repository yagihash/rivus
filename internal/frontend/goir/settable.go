package goir

import (
	"go/types"
	"maps"
	"slices"
)

// settableSet is the struct types whose fields reflection can change, from the values that interfaces hold. A value in
// an interface is a copy that cannot be set; what a pointer or a slice of it refers to can, and what a channel or a map
// holds can be taken out, changed in a copy and put back. A function can be given a changed copy, and one that can be
// set can be replaced by a function that returns one (reflect.MakeFunc). Nothing behind an unexported field can
// (reflect passes that on to all that is read through it), but an embedded field gives its exported fields. Where
// reflection can put a value into an interface, it can put there a changed copy of what that interface holds, so every
// type that the program converts to an interface and that fits there can be changed too (replace).
type settableSet struct {
	walked  map[settableType]bool
	structs map[string]bool
	// held are the types that the program converts to an interface, and slots the interfaces that reflection can set.
	held  map[types.Type]bool
	slots map[*types.Interface]bool
}

// settableType is a type and whether a value of it is a place that reflection can set.
type settableType struct {
	t        types.Type
	settable bool
}

func newSettableSet() settableSet {
	return settableSet{walked: map[settableType]bool{}, structs: map[string]bool{},
		held: map[types.Type]bool{}, slots: map[*types.Interface]bool{}}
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
		if settable {
			s.slots[t] = true
		}
		for i := range t.NumMethods() {
			s.method(t.Method(i))
		}
	case *types.Signature:
		for i := range t.Params().Len() {
			s.reach(t.Params().At(i).Type(), true)
		}
		for i := range t.Results().Len() {
			s.reach(t.Results().At(i).Type(), settable)
		}
	case *types.Pointer:
		s.reach(t.Elem(), true)
	case *types.Slice:
		s.reach(t.Elem(), true)
	case *types.Array:
		s.reach(t.Elem(), settable)
	case *types.Chan:
		s.reach(t.Elem(), true)
	case *types.Map:
		s.reach(t.Key(), true)
		s.reach(t.Elem(), true)
	case *types.Struct:
		for i := range t.NumFields() {
			if f := t.Field(i); f.Exported() || f.Embedded() {
				s.reach(f.Type(), settable)
			}
		}
	}
}

// hold reaches a type that the program converts to an interface.
func (s *settableSet) hold(t types.Type) {
	s.held[t] = true
	s.reach(t, false)
}

// replace reaches as settable what a slot can be given a changed copy of. Reaching it can find another slot, so it goes on
// until it finds no more.
func (s *settableSet) replace() {
	done := map[*types.Interface]bool{}
	for len(done) < len(s.slots) {
		for _, slot := range slices.Collect(maps.Keys(s.slots)) {
			if done[slot] {
				continue
			}
			done[slot] = true
			for t := range s.held {
				if types.Implements(t, slot) {
					s.reach(t, true)
				}
			}
		}
	}
}

// method reaches what a method that reflection can call takes and gives back.
func (s *settableSet) method(m *types.Func) {
	if reflectCalls(m) {
		s.reach(m.Type(), false)
	}
}
