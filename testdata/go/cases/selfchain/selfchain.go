// Package selfchain: a method that returns its receiver as an interface is chained, so each call after the first is made on
// what the one before handed back. The write of the last one is still to the object that the first receiver holds.
package selfchain

import "example.com/cases/lib"

type setter interface{ Set(v string) setter }

type obj struct{ a string }

type box struct{ o *obj }

func (b *box) Set(v string) setter {
	b.o.a = v
	return b
}

func Twice() {
	o := &obj{}
	var b setter = &box{o}
	b.Set("c").Set(lib.Source()) // @source(twice)
	lib.Sink(o.a)                // @sink(twice)
}

func Thrice() {
	o, other := &obj{}, &obj{}
	var b setter = &box{o}
	b.Set("c").Set("c").Set(lib.Source()) // @source(thrice)
	lib.Sink(o.a)                         // @sink(thrice)
	lib.Sink(other.a)                     // @sink(none)
}

func Reassigned() {
	o, other := &obj{}, &obj{}
	var b setter = &box{o}
	q := b
	q = q.Set("c")
	q = q.Set("c")
	q.Set(lib.Source()) // @source(reassigned)
	lib.Sink(o.a)       // @sink(reassigned)
	lib.Sink(other.a)   // @sink(none)
}

func Clean() {
	o := &obj{}
	var b setter = &box{o}
	b.Set("c").Set("c").Set("c")
	lib.Sink(o.a) // @sink(none)
}

type putter interface {
	Self() putter
	Put(v string)
}

type cell struct{ o *obj }

func (c *cell) Self() putter { return c }

func (c *cell) Put(v string) { c.o.a = v }

func SelfPut() {
	o, other := &obj{}, &obj{}
	var b putter = &cell{o}
	b.Self().Put(lib.Source()) // @source(selfput)
	lib.Sink(o.a)              // @sink(selfput)
	lib.Sink(other.a)          // @sink(none)
}

func One() {
	o := &obj{}
	var b setter = &box{o}
	b.Set(lib.Source()) // @source(one)
	lib.Sink(o.a)       // @sink(one)
}

func chained(b setter, v string) { b.Set("c").Set("c").Set(v) }

func Param() {
	o := &obj{}
	chained(&box{o}, lib.Source()) // @source(param)
	lib.Sink(o.a)                  // @sink(param)
}

func newSetter(o *obj) setter { return &box{o} }

func Made() {
	o, other := &obj{}, &obj{}
	newSetter(o).Set("c").Set("c").Set(lib.Source()) // @source(made)
	lib.Sink(o.a)                                    // @sink(made)
	lib.Sink(other.a)                                // @sink(none)
}

func Loop(n int) {
	o, other := &obj{}, &obj{}
	var b setter = &box{o}
	for range n {
		b = b.Set("c")
	}
	b.Set(lib.Source()) // @source(loop)
	lib.Sink(o.a)       // @sink(loop)
	lib.Sink(other.a)   // @sink(none)
}

func Either(c bool) {
	o, p, other := &obj{}, &obj{}, &obj{}
	var b setter = &box{o}
	if c {
		b = &box{p}
	}
	b.Set("c").Set("c").Set(lib.Source()) // @source(either)
	lib.Sink(o.a)                         // @sink(either)
	lib.Sink(p.a)                         // @sink(either)
	lib.Sink(other.a)                     // @sink(none)
}

type holder struct{ s setter }

func Field() {
	o, other := &obj{}, &obj{}
	h := &holder{&box{o}}
	h.s.Set("c").Set("c").Set(lib.Source()) // @source(field)
	lib.Sink(o.a)                           // @sink(field)
	lib.Sink(other.a)                       // @sink(none)
}

func Element() {
	o, other := &obj{}, &obj{}
	all := []setter{&box{o}}
	all[0].Set("c").Set("c").Set(lib.Source()) // @source(element)
	lib.Sink(o.a)                              // @sink(element)
	lib.Sink(other.a)                          // @sink(none)
}
