package taint

import (
	"maps"

	"github.com/yagihash/rivus/internal/ir"
)

// elemName is the name of an element type as the tables of the cells of keys know it (keyindex.go, keyedelem.go): behind its
// aliases, without the "*" of a pointer to it. An alias is the same type, so what is found out under one name (the key field, a
// write of it, a read at a constant index) holds under all of them. elemNameOf is the only maker of one from a type of the IR.
type elemName ir.TypeID

func elemNameOf(canon ir.TypeCanon, t ir.TypeID) elemName {
	return elemName(elemType(ir.TypeID(canon.Canon(string(t)))))
}

// elemCanon is the canon that the cells of keys read the types with: the aliases of the program, and its named pointer types
// as the pointers they stand for, so that a field written through a `type P *T` is a field of a T.
func (e *Engine) elemCanon() ir.TypeCanon {
	canon := e.prog.IR.CanonType()
	if len(e.prog.IR.NamedPointers) == 0 {
		return canon
	}
	out := maps.Clone(canon)
	if out == nil {
		out = ir.TypeCanon{}
	}
	for _, p := range e.prog.IR.NamedPointers {
		out[string(p.Name)] = string(p.Target)
	}
	return out
}
