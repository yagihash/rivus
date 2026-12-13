package taint

import "strings"

// keepsElemKind says whether a cell that a summary read whole (the parameter itself, not a part of it) was found at the key
// cell ("[k]") or the value cell ("[]") of a map: the callee gave the value on without telling the two apart (`return m`), so
// each goes to the same kind of cell below the destination. Written to the destination itself, the two are mixed: a read of
// the keys then finds a value (and the other way round).
func keepsElemKind(rel string) bool {
	return strings.HasPrefix(rel, "/[k]") || strings.HasPrefix(rel, "/[]") || strings.HasPrefix(rel, "/"+keySegPrefix)
}

// isGoFuncID says whether the function is Go's (not Dart's and not Rust's, whose paths have "::"). The keeping of the cells of a
// map is made for Go: the other languages' key and value cells are not told apart the same way, and a change there lowered a
// control of the Dart programs.
func isGoFuncID(id string) bool { return !isDartFunc(id) && !strings.Contains(id, "::") }
