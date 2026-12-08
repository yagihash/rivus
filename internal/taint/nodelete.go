package taint

import "github.com/yagihash/rivus/internal/ir"

// A map whose key is deleted has a cell for each constant key only where the order of the function is looked at: the delete
// is a strong write of the cell of its key (strong.go), and a read does not see what a strong write took away only through
// the order (cellorder.go). A function the order is not looked at (it has a defer or an exception edge, too many blocks)
// takes nothing out of the cell on a delete, so the lookup of the deleted key would find its value, as a flow with no note
// that the cells cannot tell. Such a lookup reads any element instead: it finds the value, as before, and says that the
// elements are not told apart (container_element_imprecision). Only the functions that have a map of Index 1 (the alloc of
// a map that has deletes of a constant key) do so: the other maps keep their cells.

// hasDeletedMap reports whether the function makes a map that has a delete of a key that has a cell (goir/mapelem.go).
func (s *state) hasDeletedMap() bool {
	if s.deletedMaps != 0 {
		return s.deletedMaps > 0
	}
	s.deletedMaps = -1
	if isDartFunc(s.fn.ID) {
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
