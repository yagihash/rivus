package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// holdsInterface says whether addr is the address of a variable of an interface type, by the types alone: what was stored in
// it says nothing where a call returned it, and a package variable is stored elsewhere. (isInterfaceCell goes by the stores.)
func (s *state) holdsInterface(addr *sg.Value) bool {
	t := addr.Type
	if addr.Kind == sg.KGlobal {
		if declared, ok := s.eng.prog.GlobalType[addr.Name]; ok {
			t = declared
		}
	}
	canon := s.eng.prog.IR.CanonType() // a load gives the type behind an alias
	elem, ok := strings.CutPrefix(canon.Canon(string(t)), "*")
	if !ok {
		// a pointer of a defined type (type P *any): its name does not tell what it points to
		return addr.Class == ir.ClassPointer
	}
	return s.isInterfaceType(ir.TypeID(elem))
}

// isInterfaceType says whether t, a canonical type (CanonType), is an interface type.
func (s *state) isInterfaceType(t ir.TypeID) bool {
	return isAny(t) || strings.HasPrefix(string(t), "interface{") || strings.HasPrefix(string(t), "interface {") ||
		s.eng.interfaceTypes()[t]
}

// isInterfaceSlice says whether t is the type of a slice whose elements are interface values. A named slice type is not told:
// its name does not say what its elements are.
func (s *state) isInterfaceSlice(t ir.TypeID) bool {
	elem, ok := strings.CutPrefix(string(t), "[]")
	return ok && s.isInterfaceType(ir.TypeID(s.eng.prog.IR.CanonType().Canon(elem)))
}

// interfaceTypes are the types that a value of the program has as an interface: a read of a variable of a named interface
// type has one.
func (e *Engine) interfaceTypes() map[ir.TypeID]bool {
	e.ifaceTypesOnce.Do(func() {
		e.ifaceTypes = map[ir.TypeID]bool{}
		canon := e.prog.IR.CanonType()
		for _, fn := range e.prog.Funcs {
			for _, b := range fn.Blocks {
				for _, in := range b.Instrs {
					for _, d := range in.Dsts {
						if d.Class == ir.ClassInterface {
							e.ifaceTypes[ir.TypeID(canon.Canon(string(d.Type)))] = true
						}
					}
				}
			}
		}
	})
	return e.ifaceTypes
}
