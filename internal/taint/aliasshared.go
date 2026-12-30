package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// sharedObjectAliases are the entries of a Go function for an object that is not its parameters' and that its own body puts, by
// pointer, into a field of a parameter and also hands back (`b.o = o; return o`: the result is what b.o points to, aliasRet) or
// puts into a field of another parameter (`a.o = o; b.o = o`: a.o points to what b.o points to, OutParam). The caller then has
// two ways to one object, and a write through either is read through the other. Only that relation is said, of the stores of the
// function itself and of pointer results, not the other aliases that the object has (summaryAliases). Not an element of a list
// or a map, also of one that a field holds (`t.m[k] = o`): which element it is is not told here, and the object would be every
// one. The stores are not ordered: a field that was given another object before the return is said too, with the pointer_alias
// note of every alias.
func (s *state) sharedObjectAliases() []AliasOut {
	type field struct {
		param int
		path  string
	}
	held := map[Root][]field{} // in the order of the stores
	var objects []Root
	s.objectStores(func(o Root, slot Loc) {
		p, ok := s.paramRoot[slot.Root]
		if !ok || slot.Root.V.Kind != sg.KParam || slot.Path == "" || strings.Contains(slot.Path, "[") {
			return
		}
		if f := (field{p, slot.Path}); !slices.Contains(held[o], f) {
			if held[o] == nil {
				objects = append(objects, o)
			}
			held[o] = append(held[o], f)
		}
	})
	if len(objects) == 0 {
		return nil
	}
	// Spare: these must not push the other aliases of the function out of its summary (boundAliases)
	var out []AliasOut
	for _, o := range objects {
		for i, a := range held[o] {
			for _, b := range held[o][i+1:] {
				if a.param != b.param {
					out = append(out, AliasOut{Kind: OutParam, Index: a.param, Path: a.path, Param: b.param, TPath: b.path + "/*", Spare: true})
				}
			}
		}
	}
	s.resultLocs(func(i int, r *sg.Value, l Loc) {
		if !pointerLike(r) || l.Path != "" {
			return
		}
		for _, f := range held[l.Root] {
			out = append(out, AliasOut{Kind: aliasRet, Index: i, Param: f.param, TPath: f.path + "/*", Spare: true})
		}
	})
	return out
}

// objectStores calls f, in the order of the stores, with each object that is not a parameter's or a package variable's and each
// cell that a store of the function itself puts a pointer to it into.
func (s *state) objectStores(f func(o Root, slot Loc)) {
	for _, in := range s.ptrStores {
		if in.Op != ir.OpFieldStore && in.Op != ir.OpIndexStore {
			continue
		}
		v := storedValue(in)
		if !pointerLike(v) {
			continue
		}
		for _, o := range s.locs(v) {
			if _, given := s.paramRoot[o.Root]; given || o.Path != "" || o.Root.V == nil || o.Root.V.Kind == sg.KGlobal {
				continue
			}
			for _, slot := range s.slotsOf(in) {
				f(o.Root, slot)
			}
		}
	}
}
