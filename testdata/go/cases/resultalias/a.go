// Package resultalias: a function makes an object and hands back two ways to it: the object twice, the object and a result
// that holds it, or two results that hold it. A function that only hands the results on hands the relation on too (wrap.go).
package resultalias

import "example.com/cases/lib"

type O struct{ val string }

type C struct{ o *O }

func twice() (*O, *O) {
	o := &O{}
	return o, o
}

func thrice() (*O, *O, *O) {
	o := &O{}
	return o, o, o
}

func holdBoth() (*C, *O) {
	o := &O{}
	return &C{o}, o
}

func bothHold() (*C, *C) {
	o := &O{}
	return &C{o}, &C{o}
}

func byValue() (C, *O) {
	o := &O{}
	return C{o}, o
}

func Twice() {
	a, b := twice()
	a.val = lib.Source() // @source(twice)
	lib.Sink(b.val)      // @sink(twice)
}

func TwiceBack() {
	a, b := twice()
	b.val = lib.Source() // @source(back)
	lib.Sink(a.val)      // @sink(back)
}

// Two calls make two objects.
func OtherCall() {
	a, b := twice()
	c, d := twice()
	_, _ = b, c
	a.val = lib.Source()
	lib.Sink(d.val) // @sink(none)
}

func Thrice() {
	_, b, c := thrice()
	b.val = lib.Source() // @source(thrice)
	lib.Sink(c.val)      // @sink(thrice)
}

func ThroughField() {
	c, o := holdBoth()
	c.o.val = lib.Source() // @source(field)
	lib.Sink(o.val)        // @sink(field)
}

func ThroughObject() {
	c, o := holdBoth()
	o.val = lib.Source() // @source(object)
	lib.Sink(c.o.val)    // @sink(object)
}

func OtherHold() {
	c, o := holdBoth()
	c2, o2 := holdBoth()
	_, _ = o, c2
	c.o.val = lib.Source()
	lib.Sink(o2.val) // @sink(none)
}

func TwoFields() {
	a, b := bothHold()
	a.o.val = lib.Source() // @source(fields)
	lib.Sink(b.o.val)      // @sink(fields)
}

func ByValue() {
	c, o := byValue()
	c.o.val = lib.Source() // @source(value)
	lib.Sink(o.val)        // @sink(value)
}

func two() (*O, *O) {
	return &O{}, &O{}
}

func TwoObjects() {
	a, b := two()
	a.val = lib.Source()
	lib.Sink(b.val) // @sink(none)
}

// No one return hands back one object twice.
func crossed(x bool) (*O, *O) {
	o, p := &O{}, &O{}
	if x {
		return o, p
	}
	return p, o
}

func Crossed() {
	a, b := crossed(true)
	a.val = lib.Source()
	lib.Sink(b.val) // @sink(none)
}

func replaced() (*C, *O) {
	o := &O{}
	c := &C{o}
	c.o = &O{}
	return c, o
}

// The field was given another object before the return: the stores are not ordered, so the flow is still said, with a note.
func Replaced() {
	c, o := replaced()
	c.o.val = lib.Source() // @source(replaced)
	lib.Sink(o.val)        // @sink(replaced)
}

// The object is in a struct that a result handed back by pointer holds by value: a literal copies it in.
type Base struct {
	o    *O
	kept *O
}

type S struct{ Base }

func embed() (*S, *O) {
	o := &O{}
	return &S{Base{o: o, kept: &O{}}}, o
}

func bothEmbed() (*S, *S) {
	o := &O{}
	return &S{Base{o: o}}, &S{Base{o: o}}
}

func EmbeddedField() {
	s, o := embed()
	s.o.val = lib.Source() // @source(embedfield)
	lib.Sink(o.val)        // @sink(embedfield)
}

func EmbeddedObject() {
	s, o := embed()
	o.val = lib.Source() // @source(embedobject)
	lib.Sink(s.o.val)    // @sink(embedobject)
}

func EmbeddedOtherField() {
	s, o := embed()
	o.val = lib.Source()
	lib.Sink(s.kept.val) // @sink(none)
}

func TwoEmbedded() {
	a, b := bothEmbed()
	a.o.val = lib.Source() // @source(embedboth)
	lib.Sink(b.o.val)      // @sink(embedboth)
}
