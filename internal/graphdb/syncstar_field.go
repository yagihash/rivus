package graphdb

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A generator or a Stream that an object holds in a field (`Holder(inner())`, then `yield* this.it` in a method of Holder) is
// followed through the field the way it is through a parameter: the value read from the field comes from every value stored
// into a field of that name, and a value stored into it goes only to loops when every read of that field goes only to loops.
// A field is matched by its name; when another type of object has a field of the same name (a subclass, an unrelated class)
// the value is not told apart from it, so the read says it may come from elsewhere (origins) and the store is not deferred
// (usedForIteration): the call keeps its edge.

// fieldAccesses are the field_load and field_store instructions of a field name, read when the program was indexed.
type fieldAccesses struct {
	loads, stores []*sg.Instr
}

// fieldKey gives the field a field_load or a field_store reads or writes ("" when it is not one).
func fieldKey(in *sg.Instr) string {
	if (in.Op != ir.OpFieldLoad && in.Op != ir.OpFieldStore) || in.IR == nil || in.IR.Field == "" || len(in.Args) == 0 || in.Args[0] == nil {
		return ""
	}
	return in.IR.Field
}

func (s *syncStar) indexField(in *sg.Instr) {
	k := fieldKey(in)
	if k == "" {
		return
	}
	a := s.fields[k]
	if a == nil {
		a = &fieldAccesses{}
		s.fields[k] = a
	}
	switch {
	case in.Op == ir.OpFieldLoad && len(in.Dsts) == 1 && in.Dsts[0] != nil:
		a.loads = append(a.loads, in)
	case in.Op == ir.OpFieldStore && len(in.Args) == 2 && in.Args[1] != nil:
		a.stores = append(a.stores, in)
	}
}

// sameObjects says whether every access of the field is on an object of the type of the instruction's own: otherwise the field
// of that name may be another class's.
func (a *fieldAccesses) sameObjects(in *sg.Instr) bool {
	t := in.Args[0].Type
	if t == "" {
		return false
	}
	for _, x := range a.loads {
		if x.Args[0].Type != t {
			return false
		}
	}
	for _, x := range a.stores {
		if x.Args[0].Type != t {
			return false
		}
	}
	return true
}

// fieldOrigins adds the generators of the values that were stored into the field that the field_load reads.
func (s *syncStar) fieldOrigins(in *sg.Instr, depth int, seen map[*sg.Value]bool, gens map[*sg.Func]bool, out map[ir.FuncID]bool) (unknown bool) {
	a := s.fields[fieldKey(in)]
	if a == nil || len(a.stores) == 0 {
		return true // stored nowhere in the project: a parameter nobody passes, or a value set by code that was not read
	}
	if !a.sameObjects(in) {
		unknown = true
	}
	for _, st := range a.stores {
		if s.origins(st.Args[1], depth+1, seen, gens, out) {
			unknown = true
		}
	}
	return unknown
}

// fieldOnlyIterated says whether what is stored into the field by the field_store goes only to loops: every read of the field does.
func (s *syncStar) fieldOnlyIterated(u *sg.Instr, v *sg.Value, depth int, seen map[*sg.Value]bool) bool {
	a := s.fields[fieldKey(u)]
	// a field that nothing reads in the project may still be read where it is not followed (a getter of an interface, code outside
	// the project): the object is alive, so the call keeps its edge
	if a == nil || len(a.loads) == 0 || len(u.Args) != 2 || u.Args[1] != v || u.Args[0] == v || !a.sameObjects(u) {
		return false
	}
	for _, l := range a.loads {
		if !s.onlyIterated(l.Dsts[0], depth+1, seen) {
			return false
		}
	}
	return true
}
