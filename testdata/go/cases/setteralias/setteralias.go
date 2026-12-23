// Package setteralias: a setter puts a pointer it was given into a field of another object it was given, and the caller writes through
// that field: the write is to the object that was given. A constructor, and a setter that only calls a setter, are not followed.
package setteralias

import "example.com/cases/lib"

type O struct{ val string }

type B struct{ o *O }

func (b *B) set(o *O) { b.o = o }

func (b *B) write(s string) { b.o.val = s }

func newB(o *O) *B { return &B{o: o} }

func (b *B) setTwice(o *O) { b.set(o) }

type Outer struct{ in B }

func (w *Outer) set(o *O) { w.in.o = o }

type L struct{ list []*O }

func (l *L) put(o *O) { l.list[0] = o }

func Direct() {
	o, b := &O{}, &B{}
	b.set(o)
	b.o.val = lib.Source() // @source(direct)
	lib.Sink(o.val)        // @sink(direct)
}

func ByMethod() {
	o, b := &O{}, &B{}
	b.set(o)
	b.write(lib.Source()) // @source(method)
	lib.Sink(o.val)       // @sink(method)
}

// Missed: a cell of a result is not said.
func ByConstructor() {
	o := &O{}
	b := newB(o)
	b.o.val = lib.Source()
	lib.Sink(o.val) // @sink(none)
}

// Missed: the alias of the setter that is called is not passed on.
func TwoSteps() {
	o, b := &O{}, &B{}
	b.setTwice(o)
	b.o.val = lib.Source()
	lib.Sink(o.val) // @sink(none)
}

func Nested() {
	o, w := &O{}, &Outer{}
	w.set(o)
	w.in.o.val = lib.Source() // @source(nested)
	lib.Sink(o.val)           // @sink(nested)
}

func Element() {
	o, l := &O{}, &L{list: make([]*O, 1)}
	l.put(o)
	l.list[0].val = lib.Source() // @source(elem)
	lib.Sink(o.val)              // @sink(elem)
}

// Another object was put in: no flow.
func OtherObject() {
	o, other, b := &O{}, &O{}, &B{}
	b.set(other)
	b.o.val = lib.Source()
	lib.Sink(o.val) // @sink(none)
}

// The object was replaced before the write: the alias does not know the order of the two calls, so the flow is still said.
func Replaced() {
	o, other, b := &O{}, &O{}, &B{}
	b.set(o)
	b.set(other)
	b.o.val = lib.Source() // @source(replaced)
	lib.Sink(o.val)        // @sink(replaced)
}
