package sharedfields

import "example.com/cases/lib"

// The relation of the two fields is kept by each function that hands the result on.

func wrap() *Pair { return pair() }

func wrapTwice() *Pair { return wrap() }

func wrapThrice() *Pair { return wrapTwice() }

func wrapApart() *Pair { return apart() }

type Outer struct{ p *Pair }

func outer() *Outer { return &Outer{p: pair()} }

func outerKept() *Outer {
	x := wrap()
	o := &Outer{}
	o.p = x
	return o
}

func outerTwice() *Outer { return outerKept() }

func outerApart() *Outer { return &Outer{p: apart()} }

func again(n int) *Pair {
	if n > 0 {
		return again(n - 1)
	}
	return pair()
}

func Wrapped() {
	w := wrap()
	w.a.log = lib.Source() // @source(wrap)
	lib.Sink(w.b.log)      // @sink(wrap)
}

func WrappedBack() {
	w := wrap()
	w.b.log = lib.Source() // @source(wrapback)
	lib.Sink(w.a.log)      // @sink(wrapback)
}

func WrappedTwice() {
	w := wrapTwice()
	w.a.log = lib.Source() // @source(wrap2)
	lib.Sink(w.b.log)      // @sink(wrap2)
}

func WrappedThrice() {
	w := wrapThrice()
	w.a.log = lib.Source() // @source(wrap3)
	lib.Sink(w.b.log)      // @sink(wrap3)
}

func InOuter() {
	w := outer()
	w.p.a.log = lib.Source() // @source(outer)
	lib.Sink(w.p.b.log)      // @sink(outer)
}

func InOuterKept() {
	w := outerTwice()
	w.p.a.log = lib.Source() // @source(kept)
	lib.Sink(w.p.b.log)      // @sink(kept)
}

func Recursive() {
	w := again(2)
	w.a.log = lib.Source() // @source(rec)
	lib.Sink(w.b.log)      // @sink(rec)
}

func WrappedApart() {
	w := wrapApart()
	w.a.log = lib.Source()
	lib.Sink(w.b.log)
}

func OuterApart() {
	w := outerApart()
	w.p.a.log = lib.Source()
	lib.Sink(w.p.b.log)
}

func WrappedTwoCalls() {
	w := wrap()
	v := wrap()
	w.a.log = lib.Source()
	lib.Sink(v.b.log)
}

func OuterTwoCalls() {
	w := outer()
	v := outer()
	w.p.a.log = lib.Source()
	lib.Sink(v.p.b.log)
}
