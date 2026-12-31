// Package sharedalias: a function makes an object, puts it into a field of a parameter and also hands it back or puts it into a
// field of another parameter. The caller has two ways to the one object. A struct handed back by value and an object that is put in by a called setter are not followed
// here; an object that two results lead to is testdata/go/cases/resultalias.
package sharedalias

import "example.com/cases/lib"

type O struct{ val string }

type B struct{ o *O }

func build(b *B) *O {
	o := &O{}
	b.o = o
	return o
}

func link(a, b *B) {
	o := &O{}
	a.o = o
	b.o = o
}

func link3(a, b, c *B) {
	o := &O{}
	a.o = o
	b.o = o
	c.o = o
}

func ThroughField() {
	b := &B{}
	x := build(b)
	b.o.val = lib.Source() // @source(field)
	lib.Sink(x.val)        // @sink(field)
}

func ThroughResult() {
	b := &B{}
	x := build(b)
	x.val = lib.Source() // @source(result)
	lib.Sink(b.o.val)    // @sink(result)
}

// Two calls make two objects.
func OtherCall() {
	b, c := &B{}, &B{}
	x, y := build(b), build(c)
	_ = x
	b.o.val = lib.Source()
	lib.Sink(y.val) // @sink(none)
}

func FirstToSecond() {
	a, b := &B{}, &B{}
	link(a, b)
	a.o.val = lib.Source() // @source(first)
	lib.Sink(b.o.val)      // @sink(first)
}

func SecondToFirst() {
	a, b := &B{}, &B{}
	link(a, b)
	b.o.val = lib.Source() // @source(second)
	lib.Sink(a.o.val)      // @sink(second)
}

func OtherLink() {
	a, b, c, d := &B{}, &B{}, &B{}, &B{}
	link(a, b)
	link(c, d)
	a.o.val = lib.Source()
	lib.Sink(d.o.val) // @sink(none)
}

func Three() {
	a, b, c := &B{}, &B{}, &B{}
	link3(a, b, c)
	a.o.val = lib.Source() // @source(three)
	lib.Sink(c.o.val)      // @sink(three)
}

func both(a, b *B) *O {
	o := &O{}
	a.o = o
	b.o = o
	return o
}

func SecondSlot() {
	a, b := &B{}, &B{}
	x := both(a, b)
	b.o.val = lib.Source() // @source(slot)
	lib.Sink(x.val)        // @sink(slot)
}

func two(b *B) *O {
	b.o = &O{}
	other := &O{}
	return other
}

// The object handed back is not the one put into the field.
func OtherObject() {
	b := &B{}
	x := two(b)
	b.o.val = lib.Source()
	lib.Sink(x.val) // @sink(none)
}

func (b *B) build() *O {
	o := &O{}
	b.o = o
	return o
}

func Method() {
	b := &B{}
	x := b.build()
	b.o.val = lib.Source() // @source(method)
	lib.Sink(x.val)        // @sink(method)
}

func replaced(b *B) *O {
	o := &O{}
	b.o = o
	b.o = &O{}
	return o
}

// The field was given another object before the return: the stores are not ordered, so the flow is still said, with a note.
func Replaced() {
	b := &B{}
	x := replaced(b)
	b.o.val = lib.Source() // @source(replaced)
	lib.Sink(x.val)        // @sink(replaced)
}

type T struct{ m map[string]*O }

func (t *T) ensure(k string) *O {
	o, ok := t.m[k]
	if !ok {
		o = &O{}
		t.m[k] = o
	}
	return o
}

// The object is an element of a map that the callee returns: which element it is is not told in the caller, so what is written into
// the one of a key is read from that of another too (with a note).
func OtherKey() {
	t := &T{m: map[string]*O{"b": {}}}
	t.ensure("b").val = lib.Source() // @source(otherkey)
	t.ensure("a")
	lib.Sink(t.m["a"].val) // @sink(otherkey)
}

type L struct{ list []*O }

func fill(a *L, b *B) {
	o := &O{}
	a.list[0] = o
	b.o = o
}

// Missed: nor is an object that is put into an element of a list said to be the one of the other field.
func ElementAndField() {
	a, b := &L{list: make([]*O, 2)}, &B{}
	fill(a, b)
	a.list[1] = &O{}
	a.list[1].val = lib.Source()
	lib.Sink(b.o.val) // @sink(none)
}
