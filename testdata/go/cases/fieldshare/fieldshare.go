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

type bag struct {
	l []string
	m map[string]string
}

func setList(a, q *bag) { a.l = q.l }

func setMap(a, q *bag) { a.m = q.m }

func List() {
	q, a := &bag{l: make([]string, 1)}, &bag{}
	setList(a, q)
	a.l[0] = lib.Source() // @source(n8)
	lib.Sink(q.l[0])      // @sink(n8)
}

func Map() {
	q, a := &bag{m: map[string]string{}}, &bag{}
	setMap(a, q)
	a.m["x"] = lib.Source() // @source(n9)
	lib.Sink(q.m["x"])      // @sink(n9)
}

// A summary holds a bounded number of aliases. The shared fields take only the places that the other aliases leave: fill
// copies as many fields as there are places, and what it stores of its own parameter, by a longer path, is still followed.

type mid struct{ p *obj }
type big struct {
	f0  *obj
	f1  *obj
	f2  *obj
	f3  *obj
	f4  *obj
	f5  *obj
	f6  *obj
	f7  *obj
	f8  *obj
	f9  *obj
	f10 *obj
	f11 *obj
	f12 *obj
	f13 *obj
	f14 *obj
	f15 *obj
	f16 *obj
	f17 *obj
	f18 *obj
	f19 *obj
	f20 *obj
	f21 *obj
	f22 *obj
	f23 *obj
	f24 *obj
	f25 *obj
	f26 *obj
	f27 *obj
	f28 *obj
	f29 *obj
	f30 *obj
	f31 *obj
	mm  *mid
}

func fill(a, q *big, o *obj) {
	a.f0 = q.f0
	a.f1 = q.f1
	a.f2 = q.f2
	a.f3 = q.f3
	a.f4 = q.f4
	a.f5 = q.f5
	a.f6 = q.f6
	a.f7 = q.f7
	a.f8 = q.f8
	a.f9 = q.f9
	a.f10 = q.f10
	a.f11 = q.f11
	a.f12 = q.f12
	a.f13 = q.f13
	a.f14 = q.f14
	a.f15 = q.f15
	a.f16 = q.f16
	a.f17 = q.f17
	a.f18 = q.f18
	a.f19 = q.f19
	a.f20 = q.f20
	a.f21 = q.f21
	a.f22 = q.f22
	a.f23 = q.f23
	a.f24 = q.f24
	a.f25 = q.f25
	a.f26 = q.f26
	a.f27 = q.f27
	a.f28 = q.f28
	a.f29 = q.f29
	a.f30 = q.f30
	a.f31 = q.f31
	a.mm.p = o
}

func Full() {
	a, q := &big{mm: &mid{}}, &big{}
	o := &obj{}
	fill(a, q, o)
	a.mm.p.v = lib.Source() // @source(n10)
	lib.Sink(o.v)           // @sink(n10)
}
