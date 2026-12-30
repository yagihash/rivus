package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// paramStoreAliases are the OutParam entries of a Go function: a store in its own body that puts a parameter as it is into a field
// of another parameter (`b.o = o`, `l.list[0] = o`). Go says no more than that of what a parameter holds: not the aliases that the
// function has from its callees (a setter that calls a setter) and not a pointer that was loaded out of a parameter. Every one of
// those in every summary makes the summaries of a program full of pointers several times as large. What the results hold is
// resultAliases'.
func (s *state) paramStoreAliases() []AliasOut {
	var out []AliasOut
	for _, in := range s.ptrStores {
		if in.Op != ir.OpFieldStore && in.Op != ir.OpIndexStore {
			continue
		}
		// a pointer that is put into an interface value is left out: a write through it is applied with no pointer_alias note
		// (ifaceTargets), also after the field was given another object
		stored := storedValue(in)
		for _, v := range s.aliasRowSources(stored) {
			direct := pointerLike(v) && v.Kind == sg.KParam
			if !direct && v == stored {
				continue
			}
			// what the result of a row with alias refers to is said below the "/*" of an interface parameter too
			held, tpath := []*sg.Value{v}, ""
			if !direct {
				held, tpath = s.ifaceParams(v), "/*"
			}
			for _, p := range held {
				param, ok := s.paramRoot[own(p)]
				if !ok {
					continue
				}
				for _, slot := range s.slotsOf(in) {
					into, ok := s.paramRoot[slot.Root]
					if !ok || into == param || slot.Root.V.Kind != sg.KParam || slot.Path == "" || elementOfParam(slot.Path) {
						continue
					}
					out = append(out, AliasOut{Kind: OutParam, Index: into, Path: slot.Path, Param: param, TPath: tpath})
				}
			}
		}
	}
	return out
}

// isCallResult says whether v is what a call handed back.
func isCallResult(v *sg.Value) bool {
	return v != nil && v.Kind == sg.KResult && v.Instr != nil && v.Instr.Op == ir.OpCall
}

// madeResults are the objects that the function hands back by pointer and was not given: neither a parameter nor a package
// variable. A result of an interface type hands back the objects that the pointers it was made of point to (`return &M{o}` of
// a function that returns an interface). Each has the indexes of the results that it is.
func (s *state) madeResults() map[Root][]int {
	made := map[Root][]int{}
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != sg.OpReturn {
				continue
			}
			for i, r := range in.Args {
				held := s.heldByIface(r)
				if pointerLike(r) {
					held = s.locs(r)
				}
				for _, l := range held {
					if _, given := s.paramRoot[l.Root]; given || l.Path != "" || l.Root.V == nil || l.Root.V.Kind == sg.KGlobal {
						continue
					}
					if !slices.Contains(made[l.Root], i) {
						made[l.Root] = append(made[l.Root], i)
					}
				}
			}
		}
	}
	return made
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
