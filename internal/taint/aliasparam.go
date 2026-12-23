package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// paramStoreAliases are the OutParam entries of a Go function: a store in its own body that puts a parameter as it is into a field
// of another parameter (`b.o = o`, `l.list[0] = o`). Go says no more than that of what slotAliasOuts says: not the aliases that the
// function has from its callees (a setter that calls a setter), not the cells of a result (a constructor) and not a pointer that was
// loaded out of a parameter. Every one of those in every summary makes the summaries of a program full of pointers several times as
// large.
func (s *state) paramStoreAliases() []AliasOut {
	var out []AliasOut
	for _, in := range s.ptrStores {
		if in.Op != ir.OpFieldStore && in.Op != ir.OpIndexStore {
			continue
		}
		stored := []*sg.Value{storedValue(in)}
		if !pointerLike(stored[0]) {
			stored = ifacePointers(stored[0])
		}
		for _, v := range stored {
			if v.Kind != sg.KParam {
				continue
			}
			param, ok := s.paramRoot[own(v)]
			if !ok {
				continue
			}
			for _, slot := range s.slotsOf(in) {
				into, ok := s.paramRoot[slot.Root]
				// a field of the other parameter: not an element of a parameter that is itself the list or the map
				if !ok || into == param || slot.Root.V.Kind != sg.KParam || slot.Path == "" || strings.HasPrefix(slot.Path, "[") {
					continue
				}
				out = append(out, AliasOut{Kind: OutParam, Index: into, Path: slot.Path, Param: param})
			}
		}
	}
	return out
}
