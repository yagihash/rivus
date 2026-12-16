package keyedelem

import "example.com/cases/lib"

// A type that the cells of keys do not cover keeps the cells of its indexes: a read under another constant still finds the value
// (it is imprecise, as before the cells), where the types of keyedelem.go give none.

// The elements are pointers: they are read through "[]/*".
type pnt struct{ key, v string }

func PointerElems() {
	es := []*pnt{{"a", lib.Source()}, {"b", "x"}} // @source(ptr)
	out := "none"
	for _, e := range es {
		if e.key == "b" {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(ptr)
}

// Two fields tell the type apart: two names for one cell, so none of them is used.
type two struct{ k1, k2, v string }

func TwoFields() {
	es := []two{{"a", "p", lib.Source()}, {"b", "q", "x"}} // @source(two)
	out := "none"
	for _, e := range es {
		if e.k1 == "b" {
			out = e.v
		}
	}
	for _, e := range es {
		if e.k2 == "q" {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(two)
}

// A search by one field and a branch on another.
type named struct{ k, name, v string }

func findNamed(es []named, k string) string {
	for _, e := range es {
		if e.k == k {
			return e.v
		}
	}
	return "none"
}

func OtherField() {
	es := []named{{"x", "a", lib.Source()}, {"y", "b", "x"}} // @source(of)
	// The call and its result are dropped: the search by "k" is what makes "k" the key field of the type.
	out := findNamed(es, "y")
	_ = out
	out = "none"
	for _, e := range es {
		if e.name == "b" {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(of)
}

// Two elements of the same constant key: the second store does not overwrite the first (a weak update of the cell).
func SameKeyTwice() {
	es := []ent{{"a", lib.Source()}, {"a", "x"}} // @source(twice)
	out := "none"
	for _, e := range es {
		if e.key == "a" {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(twice)
}

func SameKeyTwiceSecond() {
	es := []ent{{"a", "x"}, {"a", lib.Source()}} // @source(twice2)
	out := "none"
	for _, e := range es {
		if e.key == "a" {
			out = e.v
		}
	}
	lib.Sink(out) // @sink(twice2)
}
