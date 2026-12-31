package taint

import (
	"slices"
	"strings"
)

// retPointees are the objects that a result that is "a part of an argument" (aliasRet) holds beside the place itself, for a
// Dart call, and for a Go call whose result is a pointer that an element of a list, a map or a channel holds (heldInElem): base is a location of the argument and
// tpath the path below it where the result points (`/o/*` for `return this.o`, `/[]/*` for `return q[0]`). Each step "/*" of
// the path follows the pointer that a cell holds, and a load of that cell (computeLocs) reads the pointees of the cell too: the
// objects that were put into it (ptrAlias). The same load in place reaches the same objects, and no more of them than `b.o`
// does.
func (s *state) retPointees(base Loc, tpath string) []Loc {
	cur := []Loc{base}
	followed := false
	for {
		i := derefStep(tpath)
		if i < 0 {
			break
		}
		slots := cur
		if prefix := tpath[:i]; prefix != "" {
			slots = suffix(cur, prefix[1:])
		}
		next := append(suffix(slots, "*"), s.pointees(slots)...)
		slices.SortFunc(next, cmpLoc)
		cur = slices.Compact(next)
		tpath = tpath[i+len("/*"):]
		followed = true
	}
	if !followed {
		return nil
	}
	if tpath != "" {
		cur = suffix(cur, tpath[1:])
	}
	return cur
}

// derefStep is the index of the first "/*" that is a whole step of the path, or -1.
func derefStep(p string) int {
	for from := 0; ; {
		i := strings.Index(p[from:], "/*")
		if i < 0 {
			return -1
		}
		i += from
		if i+2 == len(p) || p[i+2] == '/' {
			return i
		}
		from = i + 2
	}
}

// heldInElem says whether a result at tpath below a parameter is a pointer that an element holds (`return q[0]`, `return
// <-c`, `return s[i].f`), not the address of an element or of a part of one (`return &s[i]`): only the former is an object
// that was put there.
func heldInElem(tpath string) bool {
	return strings.Contains(tpath, "[") && strings.HasSuffix(tpath, "/*")
}
