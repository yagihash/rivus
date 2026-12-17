// Package flatshape: a slice of records whose field A is tainted and whose field B is not. Read through a copy that a
// function made (append of a spread, copy), B is tainted too: the summary of the function does not keep the shape of
// what it copied (OutElem.KeepShape), and the field B of the copy gets what the element held as a whole. A sink line
// marked @fp(tag) is such a report that is wrong today: when it is fixed the line stops being reported, and the mark
// is to be removed (internal/taint/flatshape_test.go).
package flatshape

import "example.com/cases/lib"

type Entry struct{ A, B string }

func copyList(es []Entry) []Entry { return append([]Entry(nil), es...) }

// inlineC copies in the same function: the shape is kept, B is not read from A.
func inlineC() {
	es := []Entry{{A: lib.Source(), B: "x"}} // @source(inline)
	c := append([]Entry(nil), es...)
	lib.Sink(c[0].B) // @sink(none)
}

// directC reads the field of the element without a copy.
func directC() {
	es := []Entry{{A: lib.Source(), B: "x"}} // @source(direct)
	lib.Sink(es[0].B)                        // @sink(none)
}

// copyListF reads the field that was tainted.
func copyListF() {
	es := []Entry{{A: lib.Source(), B: "x"}} // @source(listA)
	lib.Sink(copyList(es)[0].A)              // @sink(listA)
}

// copyListC reads another field of the copy that a function made.
func copyListC() {
	es := []Entry{{A: lib.Source(), B: "x"}} // @source(listB)
	lib.Sink(copyList(es)[0].B)              // @fp(listB)
}

func entries() []Entry { return []Entry{{A: lib.Source(), B: "x"}} } // @source(builtin)

// builtinCopyC reads another field of the slice that copy(c, es) filled: quiet on main (an earlier note said it was reported).
func builtinCopyC() {
	es := entries()
	c := make([]Entry, len(es))
	copy(c, es)
	lib.Sink(c[0].B) // @sink(none)
}
