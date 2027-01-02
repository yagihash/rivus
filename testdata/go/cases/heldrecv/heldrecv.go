// Package heldrecv calls an interface method on a value read from a field. Each scenario function passes a source of its
// own to such a call. One whose name ends in C can only run A there. One that ends in F may run B too, and must keep
// the flow to it: a way that the field may be written, or may not be told, that is missed drops a real flow.
package heldrecv

import "example.com/cases/lib"

type Out interface{ Put(s string) }

type A struct{}

func (A) Put(s string) { lib.Sink(s) }

type B struct{}

func (B) Put(s string) { lib.Sink(s) }

type Ix struct {
	out Out
	opt struct{ v bool }
}

func (x *Ix) Add(s string) { x.out.Put(s) }
func (x *Ix) Open(o Out)   { x.out = o }
func (x *Ix) reset()       { x.out = B{} }
func (x *Ix) Check(s string) {
	if !x.opt.v {
		x.out.Put(s)
	}
}

// other is the object that holds B, so that B is a candidate of every call.
func other() {
	b := &Ix{out: B{}}
	b.Add("k")
	b.Check("k")
}

func literalC() {
	a := &Ix{out: A{}}
	a.Add(lib.Source())
}

func newIx(o Out) *Ix { return &Ix{out: o} }

func constructorC() {
	newIx(B{}).Add("k")
	newIx(A{}).Add(lib.Source())
}

func setterC() {
	a := &Ix{}
	a.Open(A{})
	a.Add(lib.Source())
}

func otherFieldC() {
	a := &Ix{out: A{}}
	a.Check(lib.Source())
}

func add(x *Ix, s string) { x.Add(s) }

func passedOnC() {
	a := &Ix{out: A{}}
	add(a, lib.Source())
}

// W holds an implementation of Pass and is one itself: the type of the object that the call is given says nothing of
// what it holds.
type Pass interface{ Pass(s string) }

type A2 struct{}

func (A2) Pass(s string) { lib.Sink(s) }

type B2 struct{}

func (B2) Pass(s string) { lib.Sink(s) }

type W struct{ in Pass }

func (w *W) Pass(s string) {}
func (w *W) Send(s string) { w.in.Pass(s) }

func passes() {
	(&W{in: B2{}}).Send("k")
	(&W{in: &W{}}).Send("k")
}

func holderImplementsC() {
	w := &W{in: A2{}}
	w.Send(lib.Source())
}

func writtenTwiceF() {
	a := &Ix{out: A{}}
	a.out = B{}
	a.Add(lib.Source())
}

func writtenByCalleeF() {
	a := &Ix{out: A{}}
	a.reset()
	a.Add(lib.Source())
}

func writtenByClosureF() {
	a := &Ix{out: A{}}
	func() { a.out = B{} }()
	a.Add(lib.Source())
}

type holder struct{ x *Ix }

// A copy of the struct that holds the object writes the same object.
func writtenThroughCopyF() {
	a := &Ix{out: A{}}
	o := holder{a}
	p := o
	p.x.out = B{}
	a.Add(lib.Source())
}

var global *Ix

func keptGlobalF() {
	a := &Ix{out: A{}}
	global = a
	global.out = B{}
	a.Add(lib.Source())
}

func mergedF() {
	a := &Ix{out: A{}}
	b := &Ix{out: B{}}
	if lib.Source() == "" {
		a = b
	}
	a.Add(lib.Source())
}

func pick() Out {
	if lib.Source() == "" {
		return A{}
	}
	return B{}
}

func typeNotToldF() {
	a := &Ix{out: pick()}
	a.Add(lib.Source())
}

// Nothing is stored: the zero value of the field is not told, and the call keeps every candidate.
func nothingStoredF() {
	a := &Ix{}
	a.Add(lib.Source())
}

// Run calls every scenario.
func Run() {
	other()
	passes()
	literalC()
	constructorC()
	setterC()
	otherFieldC()
	passedOnC()
	holderImplementsC()
	writtenTwiceF()
	writtenByCalleeF()
	writtenByClosureF()
	writtenThroughCopyF()
	keptGlobalF()
	mergedF()
	typeNotToldF()
	nothingStoredF()
}
