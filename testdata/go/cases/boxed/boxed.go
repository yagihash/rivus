// Package boxed: a struct put into an interface by value is a copy of it: what is written through a pointer in the copy is
// written to what the original points to, and what is written to a field of the copy itself is not.
package boxed

import "example.com/cases/lib"

type obj struct{ a, b string }

type putter interface{ Put(s string) }

type wider interface{ putter }

type val struct {
	o   *obj
	own string
}

func (v val) Put(s string) { v.o.a = s }

type outer struct{ in val }

func (v outer) Put(s string) { v.in.o.a = s }

type arr struct{ a [2]*obj }

func (v arr) Put(s string) { v.a[1].a = s }

type ownOnly struct {
	o *obj
	m string
}

func (v ownOnly) Put(s string) { v.m = s }

type holder struct{ p putter }

func use(p putter, s string) { p.Put(s) }

func made(o *obj) putter { return val{o: o} }

func madeAgain(o *obj) putter { return made(o) }

func madeVar(o *obj) (putter, error) {
	var p putter = val{o: o}
	return p, nil
}

func Call() {
	o := &obj{}
	var p putter = val{o: o}
	p.Put(lib.Source()) // @source(call)
	lib.Sink(o.a)       // @sink(call)
}

func Arg() {
	o := &obj{}
	use(val{o: o}, lib.Source()) // @source(arg)
	lib.Sink(o.a)                // @sink(arg)
}

func Made() {
	o := &obj{}
	made(o).Put(lib.Source()) // @source(made)
	lib.Sink(o.a)             // @sink(made)
}

func MadeAgain() {
	o := &obj{}
	madeAgain(o).Put(lib.Source()) // @source(again)
	lib.Sink(o.a)                  // @sink(again)
}

func MadeVar() {
	o := &obj{}
	p, _ := madeVar(o)
	p.Put(lib.Source()) // @source(var)
	lib.Sink(o.a)       // @sink(var)
}

func Nested() {
	o := &obj{}
	var p putter = outer{val{o: o}}
	p.Put(lib.Source()) // @source(nested)
	lib.Sink(o.a)       // @sink(nested)
}

func Array() {
	o := &obj{}
	var p putter = arr{[2]*obj{{}, o}}
	p.Put(lib.Source()) // @source(array)
	lib.Sink(o.a)       // @sink(array)
}

func Phi() {
	o := &obj{}
	var p putter = val{o: o}
	if len(o.b) > 0 {
		p = val{o: &obj{}}
	}
	use(p, lib.Source()) // @source(phi)
	lib.Sink(o.a)        // @sink(phi)
}

func Change() {
	o := &obj{}
	var w wider = val{o: o}
	var p putter = w
	p.Put(lib.Source()) // @source(change)
	lib.Sink(o.a)       // @sink(change)
}

func Field() {
	o := &obj{}
	h := &holder{}
	h.p = val{o: o}
	h.p.Put(lib.Source()) // @source(field)
	lib.Sink(o.a)         // @sink(field)
}

func Literal() {
	o := &obj{}
	h := holder{val{o: o}}
	h.p.Put(lib.Source()) // @source(literal)
	lib.Sink(o.a)         // @sink(literal)
}

func Slice() {
	o := &obj{}
	l := []putter{val{o: o}}
	l[0].Put(lib.Source()) // @source(slice)
	lib.Sink(o.a)          // @sink(slice)
}

func Range() {
	o := &obj{}
	for _, p := range []putter{val{o: o}} {
		p.Put(lib.Source()) // @source(range)
	}
	lib.Sink(o.a) // @sink(range)
}

func Map() {
	o := &obj{}
	m := map[string]putter{"k": val{o: o}}
	m["k"].Put(lib.Source()) // @source(map)
	lib.Sink(o.a)            // @sink(map)
}

func OwnField() {
	o := &obj{}
	v := ownOnly{o: o}
	var p putter = v
	p.Put(lib.Source())
	lib.Sink(v.m) // @sink(none)
	lib.Sink(o.a) // @sink(none)
}

func OtherObject() {
	o := &obj{}
	other := &obj{}
	var p putter = val{o: o}
	p.Put(lib.Source())
	lib.Sink(other.a) // @sink(none)
}

func OtherField() {
	o := &obj{}
	var p putter = val{o: o}
	p.Put(lib.Source())
	lib.Sink(o.b) // @sink(none)
}

func Const() {
	o := &obj{}
	var p putter = val{o: o}
	p.Put("constant")
	lib.Sink(o.a) // @sink(none)
}

// (which element of the array is written is not told apart, as without the interface: the object here is in neither)
func OutsideArray() {
	o := &obj{}
	outside := &obj{}
	var p putter = arr{[2]*obj{{}, o}}
	p.Put(lib.Source())
	lib.Sink(outside.a) // @sink(none)
}

func MadeOther() {
	o := &obj{}
	made(&obj{}).Put(lib.Source())
	lib.Sink(o.a) // @sink(none)
}
