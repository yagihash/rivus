package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// holdsInterface says whether addr is the address of a variable of an interface type, by the types alone: what was stored in
// it says nothing where a call returned it, and a package variable is stored elsewhere. (isInterfaceCell goes by the stores.)
func (s *state) holdsInterface(addr *sg.Value) bool {
	t := addr.Type
	if addr.Kind == sg.KGlobal {
		globals := s.eng.prog.IR.Globals
		if i := slices.IndexFunc(globals, func(g ir.Global) bool { return g.Name == addr.Name }); i >= 0 {
			t = globals[i].Type
		}
	}
	canon := s.eng.prog.IR.CanonType() // a load gives the type behind an alias
	elem, ok := strings.CutPrefix(canon.Canon(string(t)), "*")
	if !ok {
		// a pointer of a defined type (type P *any): its name does not tell what it points to
		return addr.Class == ir.ClassPointer
	}
	return isAny(ir.TypeID(elem)) || strings.HasPrefix(elem, "interface{") || strings.HasPrefix(elem, "interface {") ||
		s.eng.interfaceTypes()[ir.TypeID(elem)]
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
