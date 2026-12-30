package keyedelem

import "example.com/cases/lib"

// An element that is a pointer of a named type is a pointer: it has no cells of keys, and a loop by the key finds what was put in.
type ptrEnt struct{ key, v string }

type namedPtr *ptrEnt

func NamedPointerElems() {
	es := []namedPtr{{key: "a", v: lib.Source()}} // @source(namedptr)
	out := "none"
	for i := range es {
		if e := es[i]; e.key == "a" {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(namedptr)
}

// A named slice or array that is written at a constant index through an address has its elements in the cells of the indexes,
// which a read of the cell of a key does not see: the element type is given up, as for an unnamed one.
type inSlice struct{ key, v string }

type slice []inSlice

func NamedSliceField() {
	es := slice{{"a", "x"}}
	es[0].v = lib.Source() // @source(namedfield)
	out := "none"
	for _, e := range es {
		if e.key == "a" {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(namedfield)
}

type byAddr struct{ key, v string }

type addrSlice []byAddr

func NamedSliceAddr() {
	es := addrSlice{{"a", "x"}}
	p := &es[0]
	p.v = lib.Source() // @source(namedaddr)
	out := "none"
	for _, e := range es {
		if e.key == "a" {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(namedaddr)
}

type inArray struct{ key, v string }

type array [1]inArray

func NamedArrayField() {
	var es array
	es[0] = inArray{"a", "x"}
	es[0].v = lib.Source() // @source(namedarr)
	out := "none"
	for _, e := range es {
		if e.key == "a" {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(namedarr)
}
