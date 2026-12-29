package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// heldDests are the objects that a decode into the variables at here writes (model.Flow.IntoHeld), v being the operand
// that is given their address: what the pointers stored there point to. Which one a variable holds at the call is not
// told, so every one that was ever stored in it is written. Where the variable is of an interface type, the maps and
// slices that it holds are not: a decode writes through a pointer that an interface holds, and puts a new value in the
// place of anything else.
func (s *state) heldDests(v *sg.Value, here []Loc) []Loc {
	held := s.elemPointees(here)
	if !s.givenInterfaceCells(v) {
		return held
	}
	boxed := s.boxedContainers()
	return slices.DeleteFunc(held, func(l Loc) bool { return boxed[l] })
}

// givenInterfaceCells says whether every address that v was made of is that of a variable of an interface type.
func (s *state) givenInterfaceCells(v *sg.Value) bool {
	ptrs := ifacePointers(v)
	return len(ptrs) > 0 && !slices.ContainsFunc(ptrs, func(p *sg.Value) bool { return !s.isInterfaceCell(p) })
}

// isInterfaceCell reads it from the type where that says so (`any`, an interface written out), and from what is stored
// there where the type has a name of its own (io.Reader).
func (s *state) isInterfaceCell(addr *sg.Value) bool {
	if t := string(addr.Type); t == "*any" || strings.HasPrefix(t, "*interface{") || strings.HasPrefix(t, "*interface {") {
		return true
	}
	stores := func(in *sg.Instr) bool {
		return in.Op == ir.OpStore && in.Args[0] == addr && in.Args[1].Class == ir.ClassInterface
	}
	return slices.ContainsFunc(s.ptrStores, stores) || slices.ContainsFunc(s.valStores, stores)
}

// boxedContainers are the maps and slices that the function puts into an interface that it stores, without what it also
// puts into one by a pointer.
func (s *state) boxedContainers() map[Loc]bool {
	boxed := map[Loc]bool{}
	var pointed []Loc
	for _, in := range s.ptrStores {
		for _, p := range ifacePointers(storedValue(in)) {
			if p.Class == ir.ClassContainer {
				for _, l := range s.locs(p) {
					boxed[l] = true
				}
			} else {
				pointed = append(pointed, s.locs(p)...)
			}
		}
	}
	for _, l := range pointed {
		delete(boxed, l)
	}
	return boxed
}
