// Package capdirect holds closures that are called only where they are made, beside closures that also leave the function.
// The captured values of the first are not copied into the closure value (it is never read); the flows through them are the
// same (internal/taint/capdirect_test.go).
package capdirect

import "example.com/cases/lib"

type box struct{ a, b, c, d, e, f string }

// A deferred closure reads a captured field.
func Deferred() {
	x := &box{a: lib.Source()} // @source(deferred)
	defer func() {
		lib.Sink(x.a) // @sink(deferred)
	}()
}

// A closure that is called where it is made writes a captured variable, which is read after it.
func Writes() {
	var out string
	x := lib.Source() // @source(writes)
	func() {
		out = x
	}()
	lib.Sink(out) // @sink(writes)
}

// A local function, called twice.
func Twice() {
	x := &box{a: lib.Source()} // @source(twice)
	var got string
	f := func(s string) { got = s + x.a }
	f("p")
	f("q")
	lib.Sink(got) // @sink(twice)
}

// A closure that is called and also returned carries what it captured.
func make_() func() {
	x := lib.Source() // @source(returned)
	f := func() {
		lib.Sink(x) // @sink(returned)
	}
	f()
	return f
}

func Returned() { make_()() }

// A closure that is called and also passed on.
func run(f func()) { f() }

func Passed() {
	x := lib.Source() // @source(passed)
	f := func() {
		lib.Sink(x) // @sink(passed)
	}
	f()
	run(f)
}

// Many closures called where made, each capturing the same filled struct (the work must not grow with their number).
func Many() {
	x := &box{a: lib.Source(), b: lib.Source(), c: lib.Source(), d: lib.Source(), e: lib.Source(), f: lib.Source()} // @source(many)
	var n string
	defer func() { n = x.a }()
	defer func() { n = x.b }()
	defer func() { n = x.c }()
	defer func() { n = x.d }()
	defer func() { n = x.e }()
	defer func() { n = x.f }()
	lib.Sink(x.a) // @sink(many)
	_ = n
}

type holder struct{ s string }

func (h *holder) emit() {
	lib.Sink(h.s) // @sink(chosen)
}

// A method value chosen by a branch and called in place stays in the function, but no one make_closure is bound by the
// call: it reads what the called value carries.
func Chosen(c bool) {
	a := &holder{lib.Source()} // @source(chosen)
	b := &holder{"x"}
	f := a.emit
	if c {
		f = b.emit
	}
	f()
}
