// Package appendalias: a setter appends a pointer it was given to a slice of a field of another object it was given, and the
// caller writes through an element of that field: the write is to the object that was given. The elements are not told apart.
package appendalias

import "example.com/cases/lib"

type O struct{ val string }

type B struct{ os []*O }

func (b *B) add(o *O) { b.os = append(b.os, o) }

func (b *B) addTwo(o, p *O) { b.os = append(b.os, o, p) }

func addTo(b *B, o *O) { b.os = append(b.os, o) }

type Outer struct{ in B }

func (w *Outer) add(o *O) { w.in.os = append(w.in.os, o) }

func Method() {
	o, b := &O{}, &B{}
	b.add(o)
	b.os[0].val = lib.Source() // @source(method)
	lib.Sink(o.val)            // @sink(method)
}

func Function() {
	o, b := &O{}, &B{}
	addTo(b, o)
	b.os[0].val = lib.Source() // @source(function)
	lib.Sink(o.val)            // @sink(function)
}

func Second() {
	o, p, b := &O{}, &O{}, &B{}
	b.addTwo(o, p)
	b.os[1].val = lib.Source() // @source(second)
	lib.Sink(p.val)            // @sink(second)
}

func Nested() {
	o, w := &O{}, &Outer{}
	w.add(o)
	w.in.os[0].val = lib.Source() // @source(nested)
	lib.Sink(o.val)               // @sink(nested)
}

// Another object was appended: no flow.
func OtherObject() {
	o, p, b := &O{}, &O{}, &B{}
	b.add(p)
	b.os[0].val = lib.Source()
	lib.Sink(o.val) // @sink(none)
}

// What another holder was given is not in this one: no flow.
func OtherHolder() {
	o, p, b, c := &O{}, &O{}, &B{}, &B{}
	c.add(o)
	b.add(p)
	b.os[0].val = lib.Source()
	lib.Sink(o.val) // @sink(none)
}

// Two objects were appended and the first element is written, which holds p when it runs: the elements are not told apart, so
// the flow to o is said too, with the note of an alias.
func EitherElement() {
	o, p, b := &O{}, &O{}, &B{}
	b.add(p)
	b.add(o)
	b.os[0].val = lib.Source() // @source(either)
	lib.Sink(o.val)            // @sink(either)
}
