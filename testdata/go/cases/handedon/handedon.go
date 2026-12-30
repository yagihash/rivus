// Package handedon: a function or a method that returns, or repackages, what another constructor handed back: what the
// constructor's result holds is held by its result too, so a write through it is a write to what the caller put in.
package handedon

import "example.com/cases/lib"

type obj struct{ a string }

type inner struct{ o *obj }

type box struct{ o *obj }

type wrapper struct{ in *inner }

type maker struct{}

func newInner(o *obj) *inner     { return &inner{o} }
func newInnerValue(o *obj) inner { return inner{o} }

// a method returns what a constructor handed back
func (maker) returned(o *obj) *inner { return newInner(o) }

// repackaged: from a function, from a method, and from a constructor that returns a value
func repacked(o *obj) *box {
	x := newInner(o)
	return &box{x.o}
}

func (maker) repacked(o *obj) *box {
	x := newInner(o)
	return &box{x.o}
}

func repackedValue(o *obj) *box {
	x := newInnerValue(o)
	return &box{x.o}
}

// the value result of a constructor, handed back by pointer
func addressOf(o *obj) *inner {
	x := newInnerValue(o)
	return &x
}

// repackaged and handed back by value
func byValue(o *obj) box {
	x := newInner(o)
	return box{x.o}
}

// a method wraps what a constructor handed back
func (maker) wrapped(o *obj) *wrapper { return &wrapper{newInner(o)} }

// a field of what a constructor handed back is stored into an object made here
func assigned(o *obj) *box {
	b := &box{}
	b.o = newInner(o).o
	return b
}

func methodReturned() {
	o := &obj{}
	maker{}.returned(o).o.a = lib.Source() // @source(methodreturned)
	lib.Sink(o.a)                          // @sink(methodreturned)
}

func ofRepacked() {
	o := &obj{}
	repacked(o).o.a = lib.Source() // @source(repacked)
	lib.Sink(o.a)                  // @sink(repacked)
}

func methodRepacked() {
	o := &obj{}
	maker{}.repacked(o).o.a = lib.Source() // @source(methodrepacked)
	lib.Sink(o.a)                          // @sink(methodrepacked)
}

func ofRepackedValue() {
	o := &obj{}
	repackedValue(o).o.a = lib.Source() // @source(repackedvalue)
	lib.Sink(o.a)                       // @sink(repackedvalue)
}

func ofAddressOf() {
	o := &obj{}
	addressOf(o).o.a = lib.Source() // @source(addressof)
	lib.Sink(o.a)                   // @sink(addressof)
}

func ofByValue() {
	o := &obj{}
	b := byValue(o)
	b.o.a = lib.Source() // @source(byvalue)
	lib.Sink(o.a)        // @sink(byvalue)
}

func methodWrapped() {
	o := &obj{}
	maker{}.wrapped(o).in.o.a = lib.Source() // @source(methodwrapped)
	lib.Sink(o.a)                            // @sink(methodwrapped)
}

func ofAssigned() {
	o := &obj{}
	assigned(o).o.a = lib.Source() // @source(assigned)
	lib.Sink(o.a)                  // @sink(assigned)
}

// Controls: a constant is written, or another object is read.

func constants() {
	o := &obj{}
	maker{}.returned(o).o.a = "c"
	lib.Sink(o.a) // @sink(none)
	repacked(o).o.a = "c"
	lib.Sink(o.a) // @sink(none)
	maker{}.repacked(o).o.a = "c"
	lib.Sink(o.a) // @sink(none)
	repackedValue(o).o.a = "c"
	lib.Sink(o.a) // @sink(none)
	addressOf(o).o.a = "c"
	lib.Sink(o.a) // @sink(none)
	b := byValue(o)
	b.o.a = "c"
	lib.Sink(o.a) // @sink(none)
	maker{}.wrapped(o).in.o.a = "c"
	lib.Sink(o.a) // @sink(none)
	assigned(o).o.a = "c"
	lib.Sink(o.a) // @sink(none)
}

func otherMethodReturned() {
	o, p := &obj{}, &obj{}
	maker{}.returned(o).o.a = lib.Source()
	lib.Sink(p.a) // @sink(none)
}

func otherRepacked() {
	o, p := &obj{}, &obj{}
	repacked(o).o.a = lib.Source()
	lib.Sink(p.a) // @sink(none)
}

func otherMethodRepacked() {
	o, p := &obj{}, &obj{}
	maker{}.repacked(o).o.a = lib.Source()
	lib.Sink(p.a) // @sink(none)
}

func otherRepackedValue() {
	o, p := &obj{}, &obj{}
	repackedValue(o).o.a = lib.Source()
	lib.Sink(p.a) // @sink(none)
}

func otherAddressOf() {
	o, p := &obj{}, &obj{}
	addressOf(o).o.a = lib.Source()
	lib.Sink(p.a) // @sink(none)
}

func otherByValue() {
	o, p := &obj{}, &obj{}
	b := byValue(o)
	b.o.a = lib.Source()
	lib.Sink(p.a) // @sink(none)
}

func otherMethodWrapped() {
	o, p := &obj{}, &obj{}
	maker{}.wrapped(o).in.o.a = lib.Source()
	lib.Sink(p.a) // @sink(none)
}

func otherAssigned() {
	o, p := &obj{}, &obj{}
	assigned(o).o.a = lib.Source()
	lib.Sink(p.a) // @sink(none)
}

// The order is not followed: the field is given another object before the return, so the finding is false. It has the
// pointer_alias note.
func replaced(o *obj) *box {
	b := &box{}
	b.o = newInner(o).o
	b.o = &obj{}
	return b
}

func ofReplaced() {
	o := &obj{}
	replaced(o).o.a = lib.Source() // @source(replaced)
	lib.Sink(o.a)                  // @sink(replaced)
}

// Only what the constructor's result holds is said: a method that also stores another parameter itself still says nothing of
// that one, and the call keeps the note.
type two struct{ a, b *obj }

func (maker) mixed(a, b *obj) *two {
	x := newInner(a)
	return &two{x.o, b}
}

func mixedHandedOn() {
	a, b := &obj{}, &obj{}
	maker{}.mixed(a, b).a.a = lib.Source() // @source(mixed)
	lib.Sink(a.a)                          // @sink(mixed)
}

func mixedStored() {
	a, b := &obj{}, &obj{}
	maker{}.mixed(a, b).b.a = lib.Source()
	lib.Sink(b.a) // @sink(none)
}

// repackaged into a struct that is copied into a field of the value handed back
type outer struct{ b box }

func nestedCopy(o *obj) outer {
	x := newInner(o)
	b := box{x.o}
	return outer{b}
}

func nestedLiteral(o *obj) outer {
	x := newInner(o)
	return outer{box{x.o}}
}

func ofNestedCopy() {
	o := &obj{}
	v := nestedCopy(o)
	v.b.o.a = lib.Source() // @source(nestedcopy)
	lib.Sink(o.a)          // @sink(nestedcopy)
}

func ofNestedLiteral() {
	o := &obj{}
	v := nestedLiteral(o)
	v.b.o.a = lib.Source() // @source(nestedliteral)
	lib.Sink(o.a)          // @sink(nestedliteral)
}

func nestedConstants() {
	o := &obj{}
	v, w := nestedCopy(o), nestedLiteral(o)
	v.b.o.a = "c"
	lib.Sink(o.a) // @sink(none)
	w.b.o.a = "c"
	lib.Sink(o.a) // @sink(none)
}

func otherNestedCopy() {
	o, p := &obj{}, &obj{}
	v := nestedCopy(o)
	v.b.o.a = lib.Source()
	lib.Sink(p.a) // @sink(none)
}

func otherNestedLiteral() {
	o, p := &obj{}, &obj{}
	v := nestedLiteral(o)
	v.b.o.a = lib.Source()
	lib.Sink(p.a) // @sink(none)
}
