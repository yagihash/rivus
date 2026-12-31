package taint

import "github.com/yagihash/rivus/internal/ir"

// elemName is the name of an element type as the tables of the cells of keys know it (keyindex.go, keyedelem.go): behind its
// aliases, without the "*" of a pointer to it. An alias is the same type, so what is found out under one name (the key field, a
// write of it, a read at a constant index) holds under all of them. elemNameOf is the only maker of one from a type of the IR.
type elemName ir.TypeID

func elemNameOf(canon ir.TypeCanon, t ir.TypeID) elemName {
	return elemName(elemType(ir.TypeID(canon.Canon(string(t)))))
}
