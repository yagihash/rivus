package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
)

// declared says what the listed types tell of a field of a type.
type declared int

const (
	declUntold declared = iota // the type, or one that it extends, is not listed
	declYes
	declNo
)

// undeclaredField walks the names of a field down from the type t, through pointers, and gives the first type that is
// listed (ir.Program.Types) and does not declare the next name, with that name. ok is false where every name is declared,
// and where the types do not tell (an interface, a generic or function-local type, a container, a supertype of the SDK).
func (e *Engine) undeclaredField(t ir.TypeID, names []string) (typ, name string, ok bool) {
	if e.prog == nil || e.prog.IR == nil {
		return "", "", false
	}
	e.loadTypes()
	canon := e.prog.IR.CanonType()
	for _, n := range names {
		id := strings.TrimSuffix(strings.TrimLeft(canon.Canon(string(t)), "*"), "?")
		next, d := e.declaredField(id, n, map[string]bool{})
		if d == declNo {
			return id, n, true
		}
		if d == declUntold {
			break
		}
		t = next
	}
	return "", "", false
}

// declaredField looks for the field in the type and in what it extends, and gives its declared type.
func (e *Engine) declaredField(id, name string, seen map[string]bool) (ir.TypeID, declared) {
	ti := e.typeInfo[id]
	if ti == nil {
		return "", declUntold
	}
	seen[id] = true
	for _, f := range ti.Fields {
		if f.Name == name {
			return f.Type, declYes
		}
	}
	out := declNo
	for _, sup := range ti.Supers {
		if seen[string(sup)] {
			continue
		}
		switch t, d := e.declaredField(string(sup), name, seen); d {
		case declYes:
			return t, d
		case declUntold:
			out = declUntold
		}
	}
	return "", out
}
