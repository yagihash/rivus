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

// fieldsAndDerefsOnly says that the path is made of fields and pointer steps ("*") only, or is empty: the cell that a summary read is
// the value itself, or a part of it below fields and pointers, so what was found below it ("/[k]", "/[]/Key") has the same place below
// the destination. A step that names an element (or a key) is left out: a callee may move the elements.
func fieldsAndDerefsOnly(path string) bool {
	for rest := path; rest != ""; {
		rest = rest[1:] // the "/"
		seg := rest
		if i := strings.IndexByte(rest, '/'); i >= 0 {
			seg, rest = rest[:i], rest[i:]
		} else {
			rest = ""
		}
		if seg == "" || seg[0] == '[' || strings.ContainsAny(seg, ":.") {
			return false
		}
	}
	return true
}

// sameCellModuloDeref says that a summary writes back to the cell of the parameter that it read: the output has the path of the
// element but for the pointer steps ("*": the callee reads a value through an interface where the caller holds a pointer). The
// elements below it keep their places, because no element is moved, so a path with element steps in it is fine here.
func sameCellModuloDeref(sameParam bool, in, out string) bool {
	return sameParam && strings.ReplaceAll(in, "/*", "") == strings.ReplaceAll(out, "/*", "")
}
