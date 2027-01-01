package goir

import (
	"go/types"
	"sort"

	"golang.org/x/tools/go/ssa"

	"github.com/yagihash/rivus/internal/ir"
)

// namedTypes are the named pointer, slice and array types that the functions reach a field through or convert a value of, or
// that a field of a listed struct is declared as, by name, each with the type it is declared as. A generic one is left out: its name holds its type arguments, which the table
// of names does not read.
type namedTypes map[string]string

func (n namedTypes) scan(fn *ssa.Function) {
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			switch in := in.(type) {
			case *ssa.FieldAddr:
				n.add(in.X.Type())
			case *ssa.MakeInterface:
				n.add(in.X.Type())
			case *ssa.Convert:
				n.add(in.X.Type())
			}
		}
	}
}

// add records t where it is such a type, and the ones that it points to.
func (n namedTypes) add(t types.Type) {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		if p, ok := types.Unalias(t).(*types.Pointer); ok {
			n.add(p.Elem())
		}
		return
	}
	if named.TypeArgs().Len() > 0 {
		return
	}
	switch u := named.Underlying().(type) {
	case *types.Pointer, *types.Slice, *types.Array:
		name := typeString(named)
		if _, seen := n[name]; seen {
			return // a type may point to itself
		}
		n[name] = typeString(u)
		if p, ok := u.(*types.Pointer); ok {
			n.add(p.Elem())
		}
	}
}

func (n namedTypes) sorted() []ir.TypeAlias {
	var out []ir.TypeAlias
	for name, target := range n {
		out = append(out, ir.TypeAlias{Name: ir.TypeID(name), Target: ir.TypeID(target)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
