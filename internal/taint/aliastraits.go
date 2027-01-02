package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// aliasTraits are the properties of a function that decide how its aliases are read and said. They are decided once, when the
// state of the function is made.
//
// sg.Program.HasEnv is a mark of the whole program (a Rust closure that captures makes it true), not of the function. So in
// a program that mixes languages, the Go and Dart functions have the properties that are made of it as the Rust ones do.
type aliasTraits struct {
	// refVars: a variable is a reference to an object, and assigning it copies nothing (Dart).
	refVars bool
	// envPointers: the pointers are read as those of a program whose closures hold what they capture in environments
	// (ptrcells.go): a function that is not Dart's, in a program with HasEnv.
	envPointers bool
	// copiesValues: a value that is assigned is a copy, and what may be shared is said through addresses that were taken:
	// neither refVars nor envPointers.
	copiesValues bool
	// copiesStructs: assigning a struct value copies it, with the pointers that it holds (structcopy.go).
	copiesStructs bool
	// boxesValues: an interface value may hold a pointer, or a copy of a struct (ifaceptr.go).
	boxesValues bool
	// typedStores: a store makes a pointer alias only when the type of the stored value says that it may hold a pointer,
	// and the builtins that put a value into an element (append, a send) are looked at: a program without HasEnv.
	typedStores bool
	// derefBodies: what a Deref of the project's own hands back is read from its body, not from the model row: a program
	// with HasEnv.
	derefBodies bool
}

// aliasTraitsOf are the properties of the function.
func (e *Engine) aliasTraitsOf(fn *sg.Func) aliasTraits {
	if fn == nil {
		return aliasTraits{}
	}
	lang := ir.LangOf(ir.FuncID(fn.ID))
	env := e.prog != nil && e.prog.HasEnv
	t := aliasTraits{
		refVars:     lang == ir.LangDart,
		envPointers: env && lang != ir.LangDart,
		boxesValues: lang == ir.LangGo,
		typedStores: !env,
		derefBodies: env,
	}
	t.copiesValues = !t.refVars && !t.envPointers
	t.copiesStructs = t.copiesValues && lang == ir.LangGo
	return t
}
