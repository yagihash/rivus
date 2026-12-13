package taint

import "strings"

// keepsElemKind says whether a cell that a summary read whole (the parameter itself, not a part of it) was found at the key
// cell ("[k]") or the value cell ("[]") of a map: the callee gave the value on without telling the two apart (`return m`), so
// each goes to the same kind of cell below the destination. Written to the destination itself, the two are mixed: a read of
// the keys then finds a value (and the other way round).
func keepsElemKind(rel string) bool {
	return strings.HasPrefix(rel, "/[k]") || strings.HasPrefix(rel, "/[]")
}
