// Package recheckwalk: shapes that the walk of recheck is asked of directly, with a source and a sink of one function
// each, whether the analysis reports the pair or not. The names say the answer: Real functions reach, Not ones are not
// said to reach.
package recheckwalk

import "example.com/cases/lib"

type box struct{ v, other string }

type step interface{ do(b *box, v string) }

type keep struct{}

func (keep) do(b *box, v string) { b.v = v }

type show struct{}

func (show) do(b *box, v string) { lib.Sink(b.v) }

// Only one of the two methods runs at the call: what one keeps the other does not show.
func NotBothImplementations(c bool) {
	var s step = keep{}
	if c {
		s = show{}
	}
	s.do(&box{}, lib.Source()) // @walk
}

func keepFn(b *box, v string) { b.v = v }

func showFn(b *box, v string) { lib.Sink(b.v) }

// The same with two function values.
func NotBothClosures(c bool) {
	f := keepFn
	if c {
		f = showFn
	}
	f(&box{}, lib.Source()) // @walk
}

// Both run, one after the other.
func RealOneAfterTheOther() {
	b := &box{}
	v := lib.Source() // @walk
	var k, s step = keep{}, show{}
	k.do(b, v)
	s.do(b, "")
}

// The whole object is written, then the field over it.
func NotOverwrittenBelow() {
	b := &box{}
	lib.FillAny(b) // @walk
	b.v = "x"
	lib.Sink(b.v)
}

func RealBesideTheOverwritten() {
	b := &box{}
	lib.FillAny(b) // @walk
	b.v = "x"
	lib.Sink(b.other)
}

func RealOverwrittenOnOneSide(c bool) {
	b := &box{}
	lib.FillAny(b) // @walk
	if c {
		b.v = "x"
	}
	lib.Sink(b.v)
}

// Through a pointer that is itself tainted, a field written over is not the pointer's taint any more.
func NotTaintedPointerOverwritten() {
	p := received() // @walk
	p.v = "x"
	lib.Sink(p.v)
}

func RealTaintedPointerOtherField() {
	p := received() // @walk
	p.v = "x"
	lib.Sink(p.other)
}

// Filled again after the write: the field holds the value again.
func RealFilledAgain() {
	b := &box{}
	b.v = "x"
	lib.FillAny(b) // @walk
	lib.Sink(b.v)
}

// What a pointer points to is not the pointer: the text read before the pointer is set to another one is the old one.
func NotThePointerItself(pp **string) {
	x := *pp
	t := lib.Source() // @walk
	*pp = &t
	lib.Sink(*x)
}

// received is a source by the rules: the pointer that it returns is tainted as a whole.
func received() *box { return &box{} }

func fresh(v string) *box {
	b := &box{}
	b.v = v
	return b
}

func clean(b *box) { b.v = "x" }

// Each round makes its own box in a callee: the write over one does not take away what another holds.
func RealBoxOfEachRound() {
	v := lib.Source() // @walk
	var first *box
	for i := range 3 {
		b := fresh(v)
		if i == 0 {
			first = b
			continue
		}
		clean(b)
		lib.Sink(first.v)
	}
}
