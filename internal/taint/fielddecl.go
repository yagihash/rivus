package taint

import (
	"maps"

	"github.com/yagihash/rivus/internal/ir"
)

// undeclaredField is ir.Declarations.Undeclared of the types of the program.
func (e *Engine) undeclaredField(t ir.TypeID, names []string) (typ, name string, ok bool) {
	if e.prog == nil || e.prog.IR == nil {
		return "", "", false
	}
	e.loadTypes()
	return ir.Declarations(e.typeInfo).Undeclared(e.prog.IR.CanonType(), t, names)
}

// declaredField reports whether the declared types have the whole field that names spell below a value of type t, so
// that the field can be read by name although no instruction of the program uses it. Only the types of Go are asked: a
// type that is not listed (an interface, a generic type) says nothing, and neither does the name a type promotes from an
// embedded one.
func (s *state) declaredField(t ir.TypeID, names []string) bool {
	e := s.eng
	if e.prog == nil || e.prog.IR == nil || ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangGo {
		return false
	}
	decls, canon := e.allDeclarations(), e.prog.IR.CanonType()
	elems := 0 // the "[]" written since the last name: each takes one container of the type it is written on
	for _, n := range names {
		if n == "[]" {
			elems++
			continue
		}
		steps, base := peelType(canon.Canon(string(t)))
		next, d := decls.Field(base, n)
		if d != ir.DeclYes || elems > containers(steps) {
			return false
		}
		t, elems = next, 0
	}
	steps, _ := peelType(canon.Canon(string(t)))
	return elems <= containers(steps)
}

// containers is how many containers are among the steps that peelType took off a type.
func containers(steps []string) (n int) {
	for _, st := range steps {
		if st == "[]" {
			n++
		}
	}
	return n
}

// allDeclarations are the types of the program and those of the libraries (ir.Program.LibraryTypes).
func (e *Engine) allDeclarations() ir.Declarations {
	e.fieldDeclsOnce.Do(func() {
		e.loadTypes()
		e.fieldDecls = ir.Declarations{}
		for i := range e.prog.IR.LibraryTypes {
			e.fieldDecls[string(e.prog.IR.LibraryTypes[i].ID)] = &e.prog.IR.LibraryTypes[i]
		}
		maps.Copy(e.fieldDecls, e.typeInfo)
	})
	return e.fieldDecls
}
