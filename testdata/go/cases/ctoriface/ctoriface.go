package ctoriface

import (
	"bytes"
	"errors"
	"io"

	"example.com/cases/lib"
)

// A function that makes an object holding what it was given and hands it back as an interface: a write through the
// result is a write to what the caller put in, as where it hands back the pointer itself.

type Putter interface{ Put(s string) }

type writer struct{ w io.Writer }

func (x *writer) Put(s string) { io.WriteString(x.w, s) } // noted

type buffer struct{ b *bytes.Buffer }

func (x *buffer) Put(s string) { x.b.WriteString(s) }

type obj struct{ a, b string }

type setter struct{ o *obj }

func (x *setter) Put(s string) { x.o.a = s }

type idle struct{ o *obj }

func (x *idle) Put(string) {}

func newWriter(w io.Writer) Putter     { return &writer{w} }
func newBuffer(b *bytes.Buffer) Putter { return &buffer{b} }
func newSetter(o *obj) Putter          { return &setter{o} }

func newChecked(o *obj) (Putter, error) {
	if o == nil {
		return nil, errors.New("no object")
	}
	return &setter{o}, nil
}

func either(one bool, a, b *obj) Putter {
	if one {
		return &setter{a}
	}
	return &idle{b}
}

type outer struct{ in *setter }

func (x *outer) Put(s string) { x.in.Put(s) }

func inner(o *obj) *setter   { return &setter{o} }
func newOuter(o *obj) Putter { return &outer{inner(o)} }

// one return of a result that is either of two made objects (a φ)
func merged(one bool, a, b *obj) Putter {
	var p Putter
	if one {
		p = &setter{a}
	} else {
		p = &setter{b}
	}
	return p
}

type generic[T any] struct {
	o *obj
	t T
}

func (x *generic[T]) Put(s string) { x.o.a = s }

func newGeneric[T any](o *obj, t T) Putter { return &generic[T]{o, t} }

func givenOrMade(s *setter, o *obj) Putter {
	if s != nil {
		return s
	}
	return &setter{o}
}

func newIdle(o *obj) Putter { return &idle{o} }

func ofWriter() {
	var b bytes.Buffer
	newWriter(&b).Put(lib.Source()) // @source(writer)
	lib.Sink(b.String())            // @sink(writer)
}

func ofBuffer() {
	var b bytes.Buffer
	newBuffer(&b).Put(lib.Source()) // @source(buffer)
	lib.Sink(b.String())            // @sink(buffer)
}

func field() {
	o := &obj{}
	newSetter(o).Put(lib.Source()) // @source(field)
	lib.Sink(o.a)                  // @sink(field)
}

func checked() {
	o := &obj{}
	p, err := newChecked(o)
	if err != nil {
		return
	}
	p.Put(lib.Source()) // @source(checked)
	lib.Sink(o.a)       // @sink(checked)
}

func twoTypes(one bool) {
	a, b := &obj{}, &obj{}
	either(one, a, b).Put(lib.Source()) // @source(two)
	lib.Sink(a.a)                       // @sink(two)
	// idle writes nothing: reported all the same, with a note, as the two results are not told apart
	lib.Sink(b.a) // @sink(two)
}

func nested() {
	o := &obj{}
	newOuter(o).Put(lib.Source()) // @source(nested)
	lib.Sink(o.a)                 // @sink(nested)
}

func ofMerged(one bool) {
	a, b := &obj{}, &obj{}
	merged(one, a, b).Put(lib.Source()) // @source(merged)
	lib.Sink(a.a)                       // @sink(merged)
	lib.Sink(b.a)                       // @sink(merged)
}

func ofGeneric() {
	o := &obj{}
	newGeneric(o, 0).Put(lib.Source()) // @source(generic)
	lib.Sink(o.a)                      // @sink(generic)
}

func made() {
	o := &obj{}
	givenOrMade(nil, o).Put(lib.Source()) // @source(made)
	lib.Sink(o.a)                         // @sink(made)
}

// controls

func otherObject() {
	o, p := &obj{}, &obj{}
	newSetter(o).Put(lib.Source())
	lib.Sink(p.a)
}

func otherField() {
	o := &obj{}
	newSetter(o).Put(lib.Source())
	lib.Sink(o.b)
}

func constant() {
	o := &obj{}
	newSetter(o).Put("const")
	lib.Sink(o.a)
	_ = lib.Source()
}

func noWrite() {
	o := &obj{}
	newIdle(o).Put(lib.Source())
	lib.Sink(o.a)
}

func notCalled() {
	o := &obj{}
	_ = newSetter(o)
	lib.Sink(o.a)
	_ = lib.Source()
}

// A method that makes the object says no alias of it: the write is not followed, with the note.
type factory struct{}

func (factory) setter(o *obj) Putter { return &setter{o} }

func byMethod() {
	o := &obj{}
	factory{}.setter(o).Put(lib.Source())
	lib.Sink(o.a) // not reached
}
