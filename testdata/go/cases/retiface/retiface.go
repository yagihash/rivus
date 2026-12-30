// Package retiface: a function that returns a pointer parameter as an interface value hands back that object, so what is
// written through the result is written to what was passed.
package retiface

import "example.com/cases/lib"

type putter interface{ Put(s string) }

type rec struct{ last, other string }

func (r *rec) Put(s string) { r.last = s }

type holder struct{ o *obj }

type obj struct{ a string }

func (h *holder) Put(s string) { h.o.a = s }

type setter struct{ o *obj }

func (s *setter) Put(v string) { s.o.a = v }

func given(r *rec) putter { return r }

func givenHolder(h *holder) putter { return h }

func wrap(r *rec) putter { return given(r) }

func orNew(s *setter, o *obj) putter {
	if s != nil {
		return s
	}
	return &setter{o}
}

func named(o *obj) (p putter) {
	defer func() {
		if r := recover(); r != nil {
			p = nil
		}
	}()
	p = &holder{o}
	return p
}

func namedGiven(r *rec) (p putter) {
	defer func() {
		if x := recover(); x != nil {
			p = nil
		}
	}()
	p = r
	return p
}

func Given() {
	x := &rec{}
	given(x).Put(lib.Source()) // @source(given)
	lib.Sink(x.last)           // @sink(given)
	lib.Sink(x.other)          // @sink(none)
}

func GivenMade() {
	o := &obj{}
	givenHolder(&holder{o}).Put(lib.Source()) // @source(made)
	lib.Sink(o.a)                             // @sink(made)
}

func Held() {
	x := &rec{}
	p := given(x)
	p.Put(lib.Source()) // @source(held)
	lib.Sink(x.last)    // @sink(held)
}

func Wrapped() {
	x := &rec{}
	wrap(x).Put(lib.Source()) // @source(wrapped)
	lib.Sink(x.last)          // @sink(wrapped)
}

func BranchGiven() {
	o := &obj{}
	s := &setter{o}
	orNew(s, &obj{}).Put(lib.Source()) // @source(branch)
	lib.Sink(o.a)                      // @sink(branch)
}

func BranchMade() {
	o := &obj{}
	orNew(nil, o).Put(lib.Source()) // @source(branchmade)
	lib.Sink(o.a)                   // @sink(branchmade)
}

func Named() {
	o := &obj{}
	named(o).Put(lib.Source()) // @source(named)
	lib.Sink(o.a)              // @sink(named)
}

func NamedGiven() {
	x := &rec{}
	namedGiven(x).Put(lib.Source()) // @source(namedgiven)
	lib.Sink(x.last)                // @sink(namedgiven)
}

func OtherObject() {
	x, y := &rec{}, &rec{}
	given(x).Put(lib.Source()) // @source(otherobj)
	lib.Sink(y.last)           // @sink(none)
}

func Constant() {
	x := &rec{}
	given(x).Put("constant")
	lib.Sink(x.last) // @sink(none)
}

func Dropped() {
	x := &rec{}
	_ = given(x)
	lib.Sink(x.last) // @sink(none)
}
