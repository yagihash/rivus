// Package elemifaceexact: the note of an element is only on what is reached through the element. What is written to and
// read from the returned value itself, or an object that is not an element, is as exact as with any other value.
package elemifaceexact

import "example.com/cases/lib"

type setter interface {
	set(v string)
	get() string
}

type box struct{ v string }

func (b *box) set(v string) { b.v = v }
func (b *box) get() string  { return b.v }

type reg struct{ all []setter }

func (r *reg) at(i int) setter { return r.all[i] }

func Same(r *reg) {
	s := r.at(0)
	s.set(lib.Source()) // @source(same)
	lib.Sink(s.get())   // @sink(same)
}

func SameLocal() {
	r := &reg{all: []setter{&box{}}}
	s := r.at(0)
	s.set(lib.Source()) // @source(samelocal)
	lib.Sink(s.get())   // @sink(samelocal)
}

func Branch(r *reg, p bool) {
	c := &box{}
	var s setter = c
	if p {
		s = r.at(0)
	}
	s.set(lib.Source()) // @source(branch)
	lib.Sink(c.v)       // @sink(branch)
}

// Beside them, a read of an element by another way: it has the note.
func Element() {
	b := &box{}
	r := &reg{all: []setter{b}}
	r.at(0).set(lib.Source()) // @source(element)
	lib.Sink(b.v)             // @sink(element)
}

type ptrBox struct{ p *string }

func (b *ptrBox) set(v string) { *b.p = v }
func (b *ptrBox) get() string  { return *b.p }

// The write is through a pointer that the element holds: what it points to is of the element, and has the note.
func Pointer() {
	a, c := "", ""
	r := &reg{all: []setter{&ptrBox{&a}, &ptrBox{&c}}}
	r.at(0).set(lib.Source()) // @source(pointer)
	lib.Sink(c)               // @sink(pointer)
}
