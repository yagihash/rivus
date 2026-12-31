package resultalias

import "example.com/cases/lib"

// A function that only hands on what another made hands the relation between the two results on too.

func wrapTwice() (*O, *O) { return twice() }

func wrapHold() (*C, *O) { return holdBoth() }

func wrapHold2() (*C, *O) { return wrapHold() }

func wrapHold3() (*C, *O) { return wrapHold2() }

func wrapBothHold() (*C, *C) { return bothHold() }

func swapHold() (*O, *C) {
	c, o := holdBoth()
	return o, c
}

func halves() (*C, *O) {
	c, _ := holdBoth()
	_, o := holdBoth()
	return c, o
}

func recurHold(n int) (*C, *O) {
	if n > 0 {
		return recurHold(n - 1)
	}
	return holdBoth()
}

func WrappedTwice() {
	a, b := wrapTwice()
	a.val = lib.Source() // @source(wraptwice)
	lib.Sink(b.val)      // @sink(wraptwice)
}

func Wrapped() {
	c, o := wrapHold()
	c.o.val = lib.Source() // @source(wrap)
	lib.Sink(o.val)        // @sink(wrap)
}

func WrappedOther() {
	c, o := wrapHold()
	c2, o2 := wrapHold()
	_, _ = o, c2
	c.o.val = lib.Source()
	lib.Sink(o2.val) // @sink(none)
}

func WrappedThrice() {
	c, o := wrapHold3()
	o.val = lib.Source() // @source(wrap3)
	lib.Sink(c.o.val)    // @sink(wrap3)
}

func WrappedFields() {
	a, b := wrapBothHold()
	a.o.val = lib.Source() // @source(wrapfields)
	lib.Sink(b.o.val)      // @sink(wrapfields)
}

func Swapped() {
	o, c := swapHold()
	c.o.val = lib.Source() // @source(swap)
	lib.Sink(o.val)        // @sink(swap)
}

func Halves() {
	c, o := halves()
	c.o.val = lib.Source()
	lib.Sink(o.val) // @sink(none)
}

func Recurred() {
	c, o := recurHold(2)
	c.o.val = lib.Source() // @source(recur)
	lib.Sink(o.val)        // @sink(recur)
}

// The wrapper written in the function that uses the results.
func WrittenHere() {
	o := &O{}
	c := &C{o}
	c.o.val = lib.Source() // @source(herewrap)
	lib.Sink(o.val)        // @sink(herewrap)
}

// Through a constructor.
func newObs(o *Logs) Core { return &obs{logs: o} }

func made() (Core, *Logs) {
	o := &Logs{}
	return newObs(o), o
}

func wrapObserved() (Core, *Logs) { return observed() }

func Made() {
	c, o := made()
	c.Write(lib.Source()) // @source(made)
	lib.Sink(o.last)      // @sink(made)
}

func WrappedObserved() {
	c, o := wrapObserved()
	c.Write(lib.Source()) // @source(wrapiface)
	lib.Sink(o.last)      // @sink(wrapiface)
}

func wrapCrossed() (*O, *O) { return crossed(true) }

func WrappedCrossed() {
	a, b := wrapCrossed()
	a.val = lib.Source()
	lib.Sink(b.val) // @sink(none)
}

func twoCalls() (*O, *O) {
	a, _ := twice()
	_, b := twice()
	return a, b
}

func TwoCalls() {
	a, b := twoCalls()
	a.val = lib.Source()
	lib.Sink(b.val) // @sink(none)
}

func OtherMade() {
	c, _ := made()
	_, o := made()
	c.Write(lib.Source())
	lib.Sink(o.last) // @sink(none)
}

// The two results of one call in the other order, and two later results of one call.

func swapTwice() (*O, *O) {
	a, b := twice()
	return b, a
}

func lastTwo() (*O, *O) {
	_, b, c := thrice()
	return b, c
}

func SwappedTwice() {
	a, b := swapTwice()
	a.val = lib.Source() // @source(swaptwice)
	lib.Sink(b.val)      // @sink(swaptwice)
}

func LastTwo() {
	a, b := lastTwo()
	a.val = lib.Source() // @source(lasttwo)
	lib.Sink(b.val)      // @sink(lasttwo)
}

// The third result is another object than the second.
func twoAndOther() (*O, *O, *O) {
	o := &O{}
	return o, o, &O{}
}

func lastOfOther() (*O, *O) {
	_, b, c := twoAndOther()
	return c, b
}

func LastOfOther() {
	a, b := lastOfOther()
	a.val = lib.Source()
	lib.Sink(b.val) // @sink(none)
}
