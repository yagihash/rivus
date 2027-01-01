package goir

import (
	"go/types"
	"sort"

	"golang.org/x/tools/go/ssa"

	"github.com/yagihash/rivus/internal/ir"
)

// namedPointers are the named pointer types that the functions reach a field through, by name, each with the pointer type
// it stands for. A generic one is left out: its name holds its type arguments, which the table of names does not read.
type namedPointers map[string]string

func (n namedPointers) scan(fn *ssa.Function) {
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			var x ssa.Value
			switch in := in.(type) {
			case *ssa.FieldAddr:
				x = in.X
			default:
				continue
			}
			named, ok := types.Unalias(x.Type()).(*types.Named)
			if !ok || named.TypeArgs().Len() > 0 {
				continue
			}
			if p, ok := named.Underlying().(*types.Pointer); ok {
				n[typeString(named)] = typeString(p)
			}
		}
	}
}

func (n namedPointers) sorted() []ir.TypeAlias {
	var out []ir.TypeAlias
	for name, target := range n {
		out = append(out, ir.TypeAlias{Name: ir.TypeID(name), Target: ir.TypeID(target)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
