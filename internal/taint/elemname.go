package taint

import "github.com/yagihash/rivus/internal/ir"

// elemName is the name of an element type as the tables of the cells of keys know it (keyindex.go, keyedelem.go): behind its
// aliases, without the "*" of a pointer to it. An alias is the same type, so what is found out under one name (the key field, a
// write of it, a read at a constant index) holds under all of them. elemNameOf is the only maker of one from a type of the IR.
type elemName ir.TypeID

func elemNameOf(canon ir.TypeCanon, t ir.TypeID) elemName {
	return elemName(elemType(ir.TypeID(canon.Canon(string(t)))))
}

// elemCanon is the canon that the cells of keys read the types with: the aliases of the program, and its named pointer, slice
// and array types as what they are declared as, so that a field written through a `type P *T` is a field of a T. It is made
// once: the analysis asks for it at appends.
func (e *Engine) elemCanon() ir.TypeCanon {
	e.elemCanonOnce.Do(func() {
		e.elemCanonTable = e.prog.IR.CanonType().With(e.prog.IR.NamedTypes)
	})
	return e.elemCanonTable
}
