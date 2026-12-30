package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
)

// elemKindBelow is where a cell that a summary read whole (the parameter itself, not a part of it) goes below the destination
// when it was found at or below an element of a container, and false when it goes to the destination itself. The callee gave
// the value on without telling its parts apart (`return m`), so each goes to the same kind of cell: written to the
// destination itself, the parts are mixed (a read of the keys of a map then finds a value, a read of one field of an element
// of a slice another one). The key cell, the value cell and the cell of a constant key stay as they are. The element of a
// constant index ("[0]", what a literal makes) goes to "[]": the callee may have put other elements before it
// (`append(head, d.rows...)`), so its number is not kept. That is done in Go only. Where no field is below it, there are no parts to keep apart, and it
// goes to the destination itself: in "[]" it would only have the note that the elements are not told apart.
func elemKindBelow(rel string, lang ir.Lang) (string, bool) {
	if strings.HasPrefix(rel, "/[k]") || strings.HasPrefix(rel, "/[]") || strings.HasPrefix(rel, "/"+keySegPrefix) {
		return rel, true
	}
	if lang == ir.LangGo && rel != "" {
		if seg, end := segAt(rel, 0); isIdxSeg(seg) && hasFieldSeg(rel[end:]) {
			return "/[]" + rel[end:], true
		}
	}
	return "", false
}

// hasFieldSeg says that a segment of the path is a field: not a pointer step, and not an element or a key.
func hasFieldSeg(path string) bool {
	for i := 0; i < len(path); {
		seg, end := segAt(path, i)
		i = end
		if seg != "*" && !strings.HasPrefix(seg, "[") {
			return true
		}
	}
	return false
}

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
