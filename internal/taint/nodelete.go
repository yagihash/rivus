package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A map whose key is deleted has a cell for each constant key only where the order of the function is looked at: the delete
// is a strong write of the cell of its key (strong.go), and a read does not see what a strong write took away only through
// the order (cellorder.go). A function the order is not looked at (it has a defer or an exception edge, too many blocks)
// takes nothing out of the cell on a delete, so the lookup of the deleted key would find its value, as a flow with no note
// that the cells cannot tell. Such a lookup reads any element instead: it finds the value, as before, and says that the
// elements are not told apart (container_element_imprecision). Only the functions that have a map of Index 1 (the alloc of
// a map that has deletes of a constant key) do so: the other maps keep their cells. And a read whose map is traced (through
// copies and phis) to the allocs of this function, none of which has a delete, keeps its cells as well: only a read that may
// be of a deleted map, or of one that is not traced (a parameter, a load, a call's result), reads any element.

// hasDeletedMap reports whether the function makes a map that has a delete of a key that has a cell (goir/mapelem.go).
func (s *state) hasDeletedMap() bool {
	if s.deletedMaps != 0 {
		return s.deletedMaps > 0
	}
	s.deletedMaps = -1
	if ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart {
		return false
	}
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.OpAlloc && in.IR != nil && in.IR.Elem == 1 {
				s.deletedMaps = 1
				return true
			}
		}
	}
	return false
}

// mayBeDeletedMap reports whether the map v may be one that has a delete of a key that has a cell: an alloc of Index 1, or a
// value that is not traced to the allocs of the function.
func mayBeDeletedMap(v *sg.Value, seen map[*sg.Value]bool) bool {
	if v == nil || v.Instr == nil || seen[v] {
		return v == nil || v.Instr == nil
	}
	seen[v] = true
	in := v.Instr
	switch in.Op {
	case ir.OpAlloc:
		return in.IR != nil && in.IR.Elem == 1
	case ir.OpCopy, sg.OpPhi:
		for _, a := range in.Args {
			if mayBeDeletedMap(a, seen) {
				return true
			}
		}
		return false
	}
	return true
}
