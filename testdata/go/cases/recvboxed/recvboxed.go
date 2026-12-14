// Package recvboxed: a call through an interface that holds a pointer, whose callee takes the pointer itself. The
// cell of a field lives under "/*" (what the interface points to) and the callee's summary names it from the receiver, so
// expandParam reads the receiver's places both at "" and at "/*" (internal/taint/summary_expand.go: recvBoxed) and the
// write to a field goes to both places as well (summary_apply.go).
package recvboxed

import "example.com/cases/lib"

type box struct {
	A string
	B string
}

func (b *box) GetA() string  { return b.A }
func (b *box) GetB() string  { return b.B }
func (b *box) SetA(s string) { b.A = s }

type getter interface {
	GetA() string
	GetB() string
	SetA(s string)
}

// What is written to a field before the box is made is read by the method of that field.
func ReadField() {
	b := &box{}
	b.A = lib.Source() // @source(recvread)
	var g getter = b
	lib.Sink(g.GetA()) // @sink(recvread)
}

// The other field is clean.
func ReadOtherField() {
	b := &box{}
	b.A = lib.Source()
	var g getter = b
	lib.Sink(g.GetB()) // @sink(none)
}

// A write through the interface reaches the field of the pointer's target, and the read through it.
func WriteThrough() {
	b := &box{}
	var g getter = b
	g.SetA(lib.Source()) // @source(recvwrite)
	lib.Sink(g.GetA())   // @sink(recvwrite)
	lib.Sink(b.A)        // @sink(recvwrite)
}

// The write is to A and the read is of B.
func WriteThroughOtherField() {
	b := &box{}
	var g getter = b
	g.SetA(lib.Source())
	lib.Sink(g.GetB()) // @sink(none)
	lib.Sink(b.B)      // @sink(none)
}
