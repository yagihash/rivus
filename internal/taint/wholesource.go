package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// A rule that makes a whole value a source (a type row, the result of a call, a field) does not speak for the fields of
// its type that have a `field: T.F` rule of their own (Engine.namedFields), nor, at a sink, for the fields that a
// received value usually does not carry (emptyreceived.go). The element that such a rule puts on the
// value remembers the type (Elem.path, which a Real element does not use otherwise), and a read below the value drops it
// at a named field. The type is forgotten, and the element is a source everywhere, as soon as the data is no longer the
// value itself or a copy of it (receivedcopy.go): another field or an element of it, what a model or a call that is not read made of it, a cut path.

// sourceElem is the element of a source that makes the whole of a value of type typ one. A type that is not known, or has
// no field of its own rule, gives the plain element.
func (s *state) sourceElem(label, origin string, typ ir.TypeID) Elem {
	e := RealElem(label, origin)
	if len(s.eng.namedFields) == 0 && len(s.eng.receivedEmpty) == 0 || typ == "" {
		return e
	}
	if key := s.typeKey(typ); s.eng.namedFields[key] != nil || s.eng.receivedEmpty[key] {
		e.path = intern(key)
	}
	return e
}

// typeKey is the name by which the rules know the type typ.
func (s *state) typeKey(typ ir.TypeID) string {
	name := string(typ)
	if s.eng.sites.Canon != nil {
		name = s.eng.sites.Canon.Canon(name)
	}
	return sites.TypeKey(name)
}

// typeOf is the type of v, "" for no value.
func typeOf(v *sg.Value) ir.TypeID {
	if v == nil {
		return ""
	}
	return v.Type
}

// anyType is a Real element that no longer stands for a value of one type: it is a source wherever it goes.
func (e Elem) anyType() Elem {
	if e.Kind == Real {
		e.path = 0
	}
	return e
}

// below is the element e of a cell as a read of the path rest below the cell finds it; false: the read does not find it.
func (s *state) below(e Elem, rest string) (Elem, bool) {
	if e.Kind != Real || e.path == 0 {
		return e, true
	}
	for rest != "" {
		step, end := segAt(rest, 0)
		if step != "*" { // what a pointer points to is the same value
			return e.anyType(), !s.eng.namedFields[e.path.str()][step]
		}
		rest = rest[end:]
	}
	return e, true
}
