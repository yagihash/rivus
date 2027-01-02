package taint

import "strings"

// What a read reads beside its own path.
//
// The part of a value that its declared type does not have is one place, "X/?" (typedpath.go), and the places of a value
// whose type is not told (an interface, a generic struct, the value of a map, a channel) keep their names. The same value
// is both: a model keeps what an object is given in its elements or by its keys ("recv[]", "recv[arg0]"), it is written
// where the type is known and read where it is not, or the other way round, or a summary hands "X/?" to a caller that does
// not know the type of X. The two names must meet. Only elements and keys do: no code reads a field that the value does not
// have, but a model reads the elements of any value.

// beside are the cells that a read of a path reads besides those of the path (readsBeside).
type beside struct {
	parts []string // the cells "X/?", each one cell
	// elemsOf is X when the path is "X/?" and hasElems is set: the elements and the keys below X are read, whole
	elemsOf  string
	hasElems bool
}

// readsBeside is what a read of p below root reads beside p:
//
//   - the part "X/?", when the types rule out a step of p below X: the writes of such a path are there (typedCell);
//   - the part "X/?" of each X above an element or a key of p that the types do not tell of;
//   - the elements and the keys below X, when p is "X/?" and X is not told to be a container: the part may be one of
//     them, under its own name.
func (s *state) readsBeside(root Root, p string) beside {
	var b beside
	if i := unknownPartAt(p); i >= 0 {
		// a slice or a map has the elements it is read by, and no part of it stands for one of them
		if _, end := s.typedWalk(Loc{root, p[:i] + "/[]"}); end != typedHeld {
			b.elemsOf, b.hasElems = p[:i], true
		}
	}
	at, end := s.typedWalk(Loc{root, p})
	switch {
	case end.ruledOut():
		b.parts = append(b.parts, p[:at]+"/"+unknownPart)
	case end == typedUntold && strings.Contains(p, "/["):
		for i := 0; i < len(p); {
			seg, next := segAt(p, i)
			if i >= at && (seg == "[]" || isCellSeg(seg) || seg == "[k]") {
				b.parts = append(b.parts, p[:i]+"/"+unknownPart)
			}
			i = next
		}
	}
	return b
}

// holds says that p is an element or a key below b.elemsOf, or a part of one.
func (b beside) holds(p string) bool {
	if !b.hasElems || !strings.HasPrefix(p, b.elemsOf) {
		return false
	}
	return strings.HasPrefix(p[len(b.elemsOf):], "/[")
}

// touched says that a write of p changes what the read of the cells of b gives.
func (b beside) touched(idx bool, p string) bool {
	for _, part := range b.parts {
		if touchesPathIdx(idx, part, p) {
			return true
		}
	}
	return b.holds(p)
}

// appendBeside appends what the cells of b hold below root. The read of the path itself has given what the enclosing
// objects hold, extended by the path as it was written (its names say which of the fields of a source is read).
func (s *state) appendBeside(out []found, root Root, b beside) []found {
	if len(b.parts) == 0 && !b.hasElems {
		return out
	}
	cm := s.cellsOf(root)
	add := func(p string) {
		for _, e := range s.elemsOf(root, p, cm[p]) {
			out = append(out, found{E: e, Cell: Loc{root, p}, Orig: e})
		}
	}
	idx := s.anyIdx
	for _, part := range b.parts {
		if !idx && !hasIdxSeg(part) {
			add(part)
			continue
		}
		// a "[k]" above the part is any element too (collectIdx)
		for _, p := range s.pathsOf(root, cm) {
			if r, _, _ := pathMatch(part, p); r == relSame {
				add(p)
			}
		}
	}
	if b.hasElems {
		for _, p := range s.pathsOf(root, cm) {
			if b.holds(p) {
				add(p)
			}
		}
	}
	return out
}
