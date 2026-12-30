package structcopy

import "example.com/cases/lib"

// The value that a step of a map range gives is a copy too, and so is an array of a named type.

type entry struct{ p *obj }
type arr [2]*obj

func setV(o *obj, v string)  { o.v = v }
func setArr(x arr, v string) { x[0].v = v }

func RangeValue() {
	a, b := &obj{}, &obj{}
	m := map[string]entry{"a": {a}}
	for _, e := range m {
		setV(e.p, lib.Source()) // @source(l1)
	}
	lib.Sink(a.v) // @sink(l1)
	lib.Sink(b.v)
}

func LookupOK() {
	a, b := &obj{}, &obj{}
	m := map[string]entry{"a": {a}}
	e, ok := m["a"]
	if ok {
		setV(e.p, lib.Source()) // @source(l2)
	}
	lib.Sink(a.v) // @sink(l2)
	lib.Sink(b.v)
}

func NamedArray() {
	a, b, other := &obj{}, &obj{}, &obj{}
	setArr(arr{a, b}, lib.Source()) // @source(l3)
	lib.Sink(a.v)                   // @sink(l3)
	lib.Sink(other.v)
}

// only the literal stores the elements: the callee reads them through a slice
type sliced [2]*obj

func setSliced(x sliced, v string) {
	s := x[:]
	s[0].v = v
}

func NamedArraySliced() {
	a, b, other := &obj{}, &obj{}, &obj{}
	setSliced(sliced{a, b}, lib.Source()) // @source(l4)
	lib.Sink(a.v)                         // @sink(l4)
	lib.Sink(other.v)
}
