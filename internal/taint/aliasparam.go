package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// paramStoreAliases are the OutParam entries of a Go function: a store in its own body that puts a parameter as it is into a field
// of another parameter (`b.o = o`, `l.list[0] = o`). Go says no more than that of what slotAliasOuts says: not the aliases that the
// function has from its callees (a setter that calls a setter), not the cells of a result that is handed back by pointer (a
// constructor; a struct handed back by value is resultCellAliases') and not a pointer that was
// loaded out of a parameter. Every one of those in every summary makes the summaries of a program full of pointers several times as
// large.
func (s *state) paramStoreAliases() []AliasOut {
	var out []AliasOut
	for _, in := range s.ptrStores {
		if in.Op != ir.OpFieldStore && in.Op != ir.OpIndexStore {
			continue
		}
		// a pointer that is put into an interface value is left out: a write through it is applied with no pointer_alias note
		// (ifaceTargets), also after the field was given another object
		v := storedValue(in)
		if !pointerLike(v) || v.Kind != sg.KParam {
			continue
		}
		param, ok := s.paramRoot[own(v)]
		if !ok {
			continue
		}
		for _, slot := range s.slotsOf(in) {
			into, ok := s.paramRoot[slot.Root]
			if !ok || into == param || slot.Root.V.Kind != sg.KParam || slot.Path == "" || elementOfParam(slot.Path) {
				continue
			}
			out = append(out, AliasOut{Kind: OutParam, Index: into, Path: slot.Path, Param: param})
		}
	}
	return out
}

// elementOfParam says whether the path below a parameter is an element of the list or the map that the parameter is, or points
// to: not a field of it. An alias at it would be one for every element, a flow from one element to another.
func elementOfParam(path string) bool {
	return strings.HasPrefix(path, "/[") || strings.HasPrefix(path, "/*/[")
}

// sentinelTarget says whether t, an argument that a Go setter stores, is what a pointer variable of a package points to (`b.set(G)`
// with `var G *O`), for which callAliases adds no alias. Such an object is often a sentinel that is put into many places, and the
// alias goes both ways: what is written into any of those places would be read out of the variable anywhere in the program, flows
// that do not happen at run time and summaries several times as large. The write through such a setter is missed. The address of a
// variable (`b.set(&G)`) is not of this kind.
func (s *state) sentinelTarget(a AliasOut, t Loc) bool {
	goAlias := !s.eng.prog.HasEnv && ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart && a.Kind == OutParam
	return goAlias && t.Root.V != nil && t.Root.V.Kind == sg.KGlobal && strings.HasPrefix(t.Path, "/*")
}
