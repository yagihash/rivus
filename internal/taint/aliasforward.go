package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// forwardedElemAliases say again, in the summary of a Go function, what its callees said that they appended to a parameter of it
// (elemHeld and elemCopies): a method that only calls the one that appends (`f.root.Add(n, NewFile(m))`) leaves the elements
// holding the same for its own caller.
func (s *state) forwardedElemAliases() []AliasOut {
	var out []AliasOut
	say := func(kind string, held map[Loc][]Loc) {
		for cell, targets := range held {
			into, ok := s.paramRoot[cell.Root]
			// not an element of the parameter itself, as for the appending function (appendedElemAliases)
			if !ok || cell.Root.V.Kind != sg.KParam || elementOfParam(cell.Path) {
				continue
			}
			for _, t := range targets {
				param, given := s.paramRoot[t.Root]
				switch {
				case given && t.Root.V.Kind == sg.KParam && param != into:
					out = append(out, AliasOut{Kind: kind, Index: into, Path: cell.Path, Param: param, TPath: t.Path, Spare: spareAppended})
				// a value made here, or by a callee that only said so (the cell's own "/*": aliasElemMade)
				case kind == aliasElemHeld && (s.madeInside(t.Root) || t == Loc{cell.Root, cell.Path + "/*"}):
					out = append(out, elemMadeAlias(into, cell.Path))
				}
			}
		}
	}
	say(aliasElemHeld, s.elemHeld)
	say(aliasElemCopy, s.elemCopies)
	return out // (boundAliases sorts them and drops the repeats)
}

func elemMadeAlias(index int, path string) AliasOut {
	return AliasOut{Kind: aliasElemMade, Index: index, Path: path, Param: index, Spare: spareAppended}
}

// madeIfaceCells are the cells that a store of this function puts an interface value into that was made of an object of the
// function's own.
func (s *state) madeIfaceCells() []Loc {
	var out []Loc
	for _, in := range s.ptrStores {
		if in.Op != ir.OpFieldStore {
			continue
		}
		v := storedValue(in)
		if v.Class != ir.ClassInterface {
			continue
		}
		held := s.heldByIface(v)
		if len(held) > 0 && !slices.ContainsFunc(held, func(l Loc) bool { return !s.madeInside(l.Root) }) {
			out = append(out, s.slotsOf(in)...)
		}
	}
	return out
}
