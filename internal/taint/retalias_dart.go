package taint

import (
	"slices"
	"strings"
)

// retPointees are the objects that a result of a Dart call that is "a part of an argument" (aliasRet) holds beside the place itself:
// base is a location of the argument and tpath the path below it where the result points (`/o/*` for `return this.o`). Each step
// "/*" of the path follows the pointer that a cell holds, and a load of that cell (OpFieldLoad in computeLocs) reads the pointees
// of the cell too: the objects that were put into it (ptrAlias). A call of a getter or a method does the same load, so it
// reaches the same objects, and no more of them than `b.o` does.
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
