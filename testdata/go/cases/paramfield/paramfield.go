package paramfield

import "example.com/cases/lib"

// A write through an interface held in a field of a pointer that was passed is not followed to what the caller put in
// the field: the call is noted. Each shape has types of its own, so that each call has the candidates that the shape says.

type obj struct{ a string }

// a function that is given the pointer

type putA interface{ Put(string) }
type setA struct{ o *obj }

func (x *setA) Put(s string) { x.o.a = s }

type holdA struct{ i putA }

func doA(h *holdA, v string) { h.i.Put(v) } // noted

func byFunc() {
	o := &obj{}
	doA(&holdA{&setA{o}}, lib.Source())
	lib.Sink(o.a) // not reached: noted
}

// a method of the object

type putB interface{ Put(string) }
type setB struct{ o *obj }

func (x *setB) Put(s string) { x.o.a = s }

type holdB struct{ i putB }

func (h *holdB) do(v string) { h.i.Put(v) } // noted

func byMethod() {
	o := &obj{}
	(&holdB{&setB{o}}).do(lib.Source())
	lib.Sink(o.a) // not reached: noted
}

// the field's object writes itself

type putC interface{ Put(string) }
type keepC struct{ last string }

func (x *keepC) Put(s string) { x.last = s }

type holdC struct{ i putC }

func (h *holdC) do(v string) { h.i.Put(v) } // noted

func intoItself() {
	x := &keepC{}
	(&holdC{x}).do(lib.Source())
	lib.Sink(x.last) // not reached: noted
}

// two levels of fields

type putD interface{ Put(string) }
type setD struct{ o *obj }

func (x *setD) Put(s string) { x.o.a = s }

type holdD struct{ i putD }
type outerD struct{ h *holdD }

func (w *outerD) do(v string) { w.h.i.Put(v) } // noted

func twoLevels() {
	o := &obj{}
	(&outerD{&holdD{&setD{o}}}).do(lib.Source())
	lib.Sink(o.a) // not reached: noted
}

// the field is given to a function that takes the interface

type putE interface{ Put(string) }
type setE struct{ o *obj }

func (x *setE) Put(s string) { x.o.a = s }

type holdE struct{ i putE }

func put(p putE, v string) { p.Put(v) }

func (h *holdE) do(v string) { put(h.i, v) } // noted

func handedOn() {
	o := &obj{}
	(&holdE{&setE{o}}).do(lib.Source())
	lib.Sink(o.a) // not reached: noted
}

// two functions may run at the call

type putF interface{ Put(string) }
type setF struct{ o *obj }

func (x *setF) Put(s string) { x.o.a = s }

type keepF struct{ last string }

func (x *keepF) Put(s string) { x.last = s }

type holdF struct{ i putF }

func (h *holdF) do(v string) { h.i.Put(v) } // noted, once

func several() {
	o := &obj{}
	(&holdF{&keepF{}}).do("")
	(&holdF{&setF{o}}).do(lib.Source())
	lib.Sink(o.a) // not reached: noted
}

// the object is made by a function that returns it with an interface from another

type putG interface{ Put(string) }
type setG struct{ o *obj }

func (x *setG) Put(s string) { x.o.a = s }

type holdG struct{ i putG }

func newSetG(o *obj) putG    { return &setG{o} }
func newHoldG(o *obj) *holdG { return &holdG{newSetG(o)} }
func (h *holdG) do(v string) { h.i.Put(v) } // noted

func made() {
	o := &obj{}
	newHoldG(o).do(lib.Source())
	lib.Sink(o.a) // not reached: noted
}

// controls: a method that does not write, and writes that are followed

type putH interface{ Put(string) }
type idle struct{}

func (idle) Put(string) {}

type holdH struct{ i putH }

func (h *holdH) do(v string) { h.i.Put(v) }

func noWrite() {
	(&holdH{idle{}}).do(lib.Source())
}

type putI interface{ Put(string) }
type setI struct{ o *obj }

func (x *setI) Put(s string) { x.o.a = s }

type holdI struct{ i putI }

func doI(h holdI, v string) { h.i.Put(v) }

func byValue() {
	o := &obj{}
	doI(holdI{&setI{o}}, lib.Source()) // @source(value)
	lib.Sink(o.a)                      // @sink(value)
}

type putJ interface{ Put(string) }
type setJ struct{ o *obj }

func (x *setJ) Put(s string) { x.o.a = s }

func doJ(p putJ, v string) { p.Put(v) }

func byParam() {
	o := &obj{}
	doJ(&setJ{o}, lib.Source()) // @source(param)
	lib.Sink(o.a)               // @sink(param)
}

// only a constant is written: there is no data to lose

type putK interface{ Put(string) }
type setK struct{ o *obj }

func (x *setK) Put(s string) { x.o.a = s }

type holdK struct{ i putK }

func (h *holdK) do() { h.i.Put("k") }

func constant() {
	(&holdK{&setK{&obj{}}}).do()
}

// the function stores into the field itself: the write is followed

type putL interface{ Put(string) }
type setL struct{ o *obj }

func (x *setL) Put(s string) { x.o.a = s }

type holdL struct{ i putL }

func (h *holdL) setHere(v string) {
	o := &obj{}
	h.i = &setL{o}
	h.i.Put(v)
	lib.Sink(o.a) // @sink(here)
}

func storedHere() {
	(&holdL{}).setHere(lib.Source()) // @source(here)
}

// it stores on one branch only

type putM interface{ Put(string) }
type setM struct{ o *obj }

func (x *setM) Put(s string) { x.o.a = s }

type holdM struct{ i putM }

func (h *holdM) do(c bool, v string) {
	if c {
		h.i = &setM{&obj{}}
	}
	h.i.Put(v)
}

func storedOnABranch() {
	o := &obj{}
	(&holdM{&setM{o}}).do(len(o.a) > 0, lib.Source()) // @source(branch)
	lib.Sink(o.a)                                     // @sink(branch)
}
