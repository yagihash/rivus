package fieldshare

import "example.com/cases/lib"

// A function that puts the pointer of a field of one parameter into a field of another leaves the two objects of its caller
// sharing what it points to: a write through either is read through the other. The sinks with no mark read another object or
// another field.

type obj struct{ v, w string }
type box struct {
	o    *obj
	name string
}
type holder struct{ in *box }

func newBox() *box { return &box{o: &obj{}} }

func set(a, q *box) { a.o = q.o }

func (a *box) take(q *box) { a.o = q.o }

func deep(a *box, h *holder) { a.o = h.in.o }

func wrapped(a, q *box) { set(a, q) }

func maybe(a, q *box, c bool) {
	if c {
		a.o = q.o
	}
}

func Setter() {
	q, other := newBox(), newBox()
	a := &box{}
	set(a, q)
	a.o.v = lib.Source() // @source(n1)
	lib.Sink(q.o.v)      // @sink(n1)
	lib.Sink(q.o.w)
	lib.Sink(other.o.v)
}

func Method() {
	q, other := newBox(), newBox()
	a := &box{}
	a.take(q)
	a.o.v = lib.Source() // @source(n2)
	lib.Sink(q.o.v)      // @sink(n2)
	lib.Sink(other.o.v)
}

func FilledHere() {
	o := &obj{}
	q := &box{o: o}
	a := &box{}
	set(a, q)
	a.o.v = lib.Source() // @source(n3)
	lib.Sink(o.v)        // @sink(n3)
	lib.Sink(o.w)
}

func OtherWay() {
	q := newBox()
	a := &box{}
	set(a, q)
	q.o.v = lib.Source() // @source(n4)
	lib.Sink(a.o.v)      // @sink(n4)
}

func Deep() {
	h := &holder{in: newBox()}
	a := &box{}
	deep(a, h)
	a.o.v = lib.Source() // @source(n5)
	lib.Sink(h.in.o.v)   // @sink(n5)
}

func Wrapped() {
	q := newBox()
	a := &box{}
	wrapped(a, q)
	a.o.v = lib.Source() // @source(n6)
	lib.Sink(q.o.v)      // @sink(n6)
}

func Maybe(c bool) {
	q := newBox()
	a := &box{}
	maybe(a, q, c)
	a.o.v = lib.Source() // @source(n7)
	lib.Sink(q.o.v)      // @sink(n7)
}

// A field of its own is not shared.
func OwnField() {
	q := newBox()
	a := &box{}
	set(a, q)
	a.name = lib.Source()
	lib.Sink(q.name)
}

// The pointers of a cell are not told apart by the order of the stores, after a call as in one function: these two are
// reported, with a pointer_alias note, and do not happen at run time.
func ReplacedAfter() {
	q := newBox()
	a := &box{}
	set(a, q)
	a.o = &obj{}
	a.o.v = lib.Source() // @source(f1)
	lib.Sink(q.o.v)      // @sink(f1)
}

func ReplacedBefore() {
	o := &obj{}
	q := &box{o: o}
	q.o = &obj{}
	a := &box{}
	set(a, q)
	a.o.v = lib.Source() // @source(f2)
	lib.Sink(o.v)        // @sink(f2)
}
