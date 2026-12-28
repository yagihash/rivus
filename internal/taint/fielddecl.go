package taint

import "github.com/yagihash/rivus/internal/ir"

// undeclaredField is ir.Declarations.Undeclared of the types of the program.
func (e *Engine) undeclaredField(t ir.TypeID, names []string) (typ, name string, ok bool) {
	if e.prog == nil || e.prog.IR == nil {
		return "", "", false
	}
	e.loadTypes()
	return ir.Declarations(e.typeInfo).Undeclared(e.prog.IR.CanonType(), t, names)
}
