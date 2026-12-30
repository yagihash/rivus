// Package retsecond: a pointer parameter that a callee hands back in a result after the first, as it is or in an interface,
// is the same object in the caller, and so is one that the callee keeps in a struct inside a struct that it returns by
// pointer.
package retsecond

import "example.com/cases/lib"

type obj struct{ a string }

type rec struct{ o *obj }

type putter interface{ Put(s string) }

func (r *rec) Put(s string) { r.o.a = s }

func second(r *rec) (bool, *rec) { return true, r }

func secondIface(r *rec) (bool, putter) { return true, r }

func both(a, b *rec) (*rec, *rec) { return a, b }

func secondOrNew(r *rec) (bool, *rec) {
	if r.o == nil {
		return false, &rec{&obj{}}
	}
	return true, r
}

func wrapSecond(r *rec) (bool, *rec) { return second(r) }

type mid struct{ o *obj }

type outer struct{ m mid }

func nested(o *obj) *outer {
	v := outer{m: mid{o}}
	return &v
}

func Second() {
	x, y := &obj{}, &obj{}
	_, p := second(&rec{x})
	p.o.a = lib.Source() // @source(second)
	lib.Sink(x.a)        // @sink(second)
	lib.Sink(y.a)        // @sink(none)
}

func SecondIface() {
	x, y := &obj{}, &obj{}
	_, p := secondIface(&rec{x})
	p.Put(lib.Source()) // @source(iface)
	lib.Sink(x.a)       // @sink(iface)
	lib.Sink(y.a)       // @sink(none)
}

func Both() {
	x, y := &obj{}, &obj{}
	_, q := both(&rec{x}, &rec{y})
	q.o.a = lib.Source() // @source(both)
	lib.Sink(y.a)        // @sink(both)
	lib.Sink(x.a)        // @sink(none)
}

func OrNew() {
	x, y := &obj{}, &obj{}
	_, p := secondOrNew(&rec{x})
	p.o.a = lib.Source() // @source(ornew)
	lib.Sink(x.a)        // @sink(ornew)
	lib.Sink(y.a)        // @sink(none)
}

func Wrapped() {
	x, y := &obj{}, &obj{}
	_, p := wrapSecond(&rec{x})
	p.o.a = lib.Source() // @source(wrapped)
	lib.Sink(x.a)        // @sink(wrapped)
	lib.Sink(y.a)        // @sink(none)
}

func Nested() {
	x, y := &obj{}, &obj{}
	nested(x).m.o.a = lib.Source() // @source(nested)
	lib.Sink(x.a)                  // @sink(nested)
	lib.Sink(y.a)                  // @sink(none)
}

func direct(o *obj) *outer { return &outer{m: mid{o}} }

func flat(o *obj) *mid {
	v := mid{o}
	return &v
}

func Direct() {
	x := &obj{}
	direct(x).m.o.a = lib.Source() // @source(direct)
	lib.Sink(x.a)                  // @sink(direct)
}

func Flat() {
	x := &obj{}
	flat(x).o.a = lib.Source() // @source(flat)
	lib.Sink(x.a)              // @sink(flat)
}

func getSecond(r *rec) (bool, *obj) { return true, r.o }

func freshSecond(r *rec) (bool, *rec) { return true, &rec{&obj{}} }

func nestedFresh(o *obj) *outer {
	v := outer{m: mid{&obj{}}}
	return &v
}

func GetSecond(r *rec, other *obj) {
	_, p := getSecond(r)
	p.a = lib.Source() // @source(get)
	lib.Sink(r.o.a)    // @sink(get)
	lib.Sink(other.a)  // @sink(none)
}

// The stores are not ordered, so the write is followed to the field that was given another object before the return too: the
// finding says that it is by an alias.
func swapSecond(r *rec, q *obj) (bool, *obj) {
	o := &obj{}
	r.o = o
	r.o = q
	return true, o
}

func Swapped(x *rec, q *obj) {
	_, p := swapSecond(x, q)
	p.a = lib.Source() // @source(swapped)
	lib.Sink(x.o.a)    // @sink(swapped)
}

func Fresh() {
	x := &obj{}
	_, p := freshSecond(&rec{x})
	p.o.a = lib.Source()
	lib.Sink(x.a) // @sink(none)
	nestedFresh(x).m.o.a = lib.Source()
	lib.Sink(x.a) // @sink(none)
}
