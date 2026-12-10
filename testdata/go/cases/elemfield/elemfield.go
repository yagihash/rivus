// Package elemfield: a write to a field of an object that a container holds, through an element of the container. The
// object is the same one that was put into the container, so what is written is read from the holder. A function whose
// name ends in F has a flow; one that ends in C has none (the field written is not the field that is read, or the object
// is another one).
package elemfield

import "example.com/cases/lib"

type Stats struct{ Last string }

type Rx struct{ St *Stats }

type Box struct{ F string }

func setViaRx(rx *Rx, m string) { rx.St.Last = m }

func fanSet(rxs []*Rx, m string) {
	for _, rx := range rxs {
		rx.St.Last = m
	}
}

func fanSetIdx(rxs []*Rx, m string) { rxs[0].St.Last = m }

// RangeLocalF writes through the elements of a slice in the same function.
func RangeLocalF() {
	st := &Stats{}
	rxs := []*Rx{{St: st}}
	for _, rx := range rxs {
		rx.St.Last = lib.Source() // @source(rangelocal)
	}
	lib.Sink(st.Last) // @sink(rangelocal)
}

// RangeLocalC reads a field that was not written.
func RangeLocalC() {
	st := &Stats{}
	rxs := []*Rx{{St: st}}
	for _, rx := range rxs {
		rx.St.Last = lib.Source()
	}
	other := &Stats{}
	lib.Sink(other.Last) // @sink(none)
}

// DirectFieldF: the elements are the objects themselves.
func DirectFieldF() {
	bs := []*Box{{}}
	for _, b := range bs {
		b.F = lib.Source() // @source(directfield)
	}
	lib.Sink(bs[0].F) // @sink(directfield)
}

// ViaCalleeF writes in a callee that gets the slice.
func ViaCalleeF() {
	st := &Stats{}
	fanSet([]*Rx{{St: st}}, lib.Source()) // @source(viacallee)
	lib.Sink(st.Last)                     // @sink(viacallee)
}

// ViaCalleeIdxF writes through an index in a callee.
func ViaCalleeIdxF() {
	st := &Stats{}
	fanSetIdx([]*Rx{{St: st}}, lib.Source()) // @source(viacalleeidx)
	lib.Sink(st.Last)                        // @sink(viacalleeidx)
}

// ViaCalleeC: the callee wrote into another object.
func ViaCalleeC() {
	st := &Stats{}
	other := &Stats{}
	fanSet([]*Rx{{St: other}}, lib.Source())
	lib.Sink(st.Last) // @sink(none)
}

// ElemRxF: the slice element itself is written through (the field of the element).
func ElemRxF() {
	st := &Stats{}
	rx := &Rx{St: st}
	rxs := []*Rx{rx}
	rxs[0].St.Last = lib.Source() // @source(elemrx)
	lib.Sink(st.Last)             // @sink(elemrx)
}

// DirectCalleeF: the pointer is a field of a struct built in the argument itself, with no slice or variable between: the base case that
// the cases around it are the same as but for one step of indirection.
func DirectCalleeF() {
	st := &Stats{}
	setViaRx(&Rx{St: st}, lib.Source()) // @source(directcallee)
	lib.Sink(st.Last)                   // @sink(directcallee)
}

// IdxVarF: the element is taken into a variable first.
func IdxVarF() {
	bs := []*Box{{}}
	b := bs[0]
	b.F = lib.Source() // @source(idxvar)
	lib.Sink(bs[0].F)  // @sink(idxvar)
}

// IdxDirectF writes through the index and reads through it.
func IdxDirectF() {
	bs := []*Box{{}}
	bs[0].F = lib.Source() // @source(idxdirect)
	lib.Sink(bs[0].F)      // @sink(idxdirect)
}

// RangeVarF: the object is held in a variable too, and read through it.
func RangeVarF() {
	bx := &Box{}
	bs := []*Box{bx}
	for _, b := range bs {
		b.F = lib.Source() // @source(rangevar)
	}
	lib.Sink(bx.F) // @sink(rangevar)
}

// RangeVarElemF reads through the slice what the range wrote.
func RangeVarElemF() {
	bx := &Box{}
	bs := []*Box{bx}
	for _, b := range bs {
		b.F = lib.Source() // @source(rangevarelem)
	}
	lib.Sink(bs[0].F) // @sink(rangevarelem)
}

// RangeOtherC: the object that is written is not the one that is read.
func RangeOtherC() {
	bx, by := &Box{}, &Box{}
	bs := []*Box{bx}
	for _, b := range bs {
		b.F = lib.Source()
	}
	lib.Sink(by.F) // @sink(none)
}

// IdxValueF: the elements of a slice of structs are written in place through the index.
func IdxValueF() {
	bs := make([]Box, 1)
	for i := range bs {
		bs[i].F = lib.Source() // @source(idxvalue)
	}
	lib.Sink(bs[0].F) // @sink(idxvalue)
}

// RangeCopyC: the loop variable of a range over structs is a copy, so the write does not reach the slice.
func RangeCopyC() {
	bs := make([]Box, 1)
	for _, b := range bs {
		b.F = lib.Source()
	}
	lib.Sink(bs[0].F) // @sink(none)
}

// RangeCopyViaIdxF: the copy is stored back into the slice.
func RangeCopyViaIdxF() {
	bs := make([]Box, 1)
	for i, b := range bs {
		b.F = lib.Source() // @source(rangecopyidx)
		bs[i] = b
	}
	lib.Sink(bs[0].F) // @sink(rangecopyidx)
}
