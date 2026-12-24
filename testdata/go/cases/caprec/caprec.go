// Package caprec holds closures made in a recursion, whose steps of captured values count in the depth of a path
// (internal/taint/capcounted.go): the flows must stay. The recursions of walk and run go through an interface.
package caprec

import "example.com/cases/lib"

type node struct {
	other string
	later func()
}

type walker interface {
	walk(w walker, d string, n *node) string
}

type impl struct{}

func (impl) walk(w walker, d string, n *node) string {
	held := d
	rest := n.other
	n.later = func() {
		n.other = held
		d = rest
	}
	if d != "" {
		w.walk(w, d, &node{later: n.later})
	}
	return held
}

func Recursive(w walker) {
	x := lib.Source() // @source(rec)
	n := &node{}
	w = impl{}
	lib.Sink(w.walk(w, x, n)) // @sink(rec)
	n.later()
	lib.Sink(n.other) // @sink(rec)
}

func (impl) run(w runner, f func() string) string {
	if f() != "" {
		return w.run(w, f)
	}
	return f()
}

type runner interface {
	run(w runner, f func() string) string
}

// Given makes its closure outside a recursion and gives it to one: its steps count.
func Given() {
	x := lib.Source() // @source(given)
	f := func() string { return x }
	lib.Sink(impl{}.run(impl{}, f)) // @sink(given)
}

// Once makes its closure outside a recursion: its steps do not count.
func Once() {
	x := lib.Source() // @source(once)
	f := func() string { return x }
	lib.Sink(f()) // @sink(once)
}

type h1 struct{ f func() string }
type h2 struct{ a h1 }
type h3 struct{ a h2 }

func hold(o *h3, x string, n int) {
	o.a.a.f = func() string { return x }
	if n > 0 {
		hold(o, x, n-1)
	}
}

// Deep holds the closure of a recursion k steps down (3 by default): what it captured stays.
func Deep() {
	x := lib.Source() // @source(deep)
	o := &h3{}
	hold(o, x, 2)
	lib.Sink(o.a.a.f()) // @sink(deep)
}

func DeepClean() {
	o := &h3{}
	hold(o, "c", 2)
	lib.Sink(o.a.a.f())
}

func holdNested(o *h3, x string, n int) {
	inner := func() string { return x }
	o.a.a.f = func() string { return inner() }
	if n > 0 {
		holdNested(o, x, n-1)
	}
}

// DeepNested is Deep with a closure that captures a closure.
func DeepNested() {
	x := lib.Source() // @source(deepnested)
	o := &h3{}
	holdNested(o, x, 2)
	lib.Sink(o.a.a.f()) // @sink(deepnested)
}

// put is given the closure and holds it k steps down: the cut is made where the callee's effect comes to the caller.
func put(o *h3, f func() string) { o.a.a.f = f }

func wrapping(o *h3, x string, n int) {
	put(o, func() string { return x })
	if n > 0 {
		wrapping(o, x, n-1)
	}
}

// DeepPut is Deep with the closure made by the caller of the function that holds it.
func DeepPut() {
	x := lib.Source() // @source(deepput)
	o := &h3{}
	wrapping(o, x, 2)
	lib.Sink(o.a.a.f()) // @sink(deepput)
}

type box struct{ s string }
type w1 struct{ f func(string) }
type w2 struct{ a w1 }
type w3 struct{ a w2 }

func holdW(o *w3, p *box, n int) {
	o.a.a.f = func(v string) { p.s = v }
	if n > 0 {
		holdW(o, p, n-1)
	}
}

// DeepWrite holds k steps down a closure that writes to what it captured.
func DeepWrite() {
	x := lib.Source() // @source(deepwrite)
	b := &box{}
	o := &w3{}
	holdW(o, b, 2)
	o.a.a.f(x)
	lib.Sink(b.s) // @sink(deepwrite)
}

// DeepWriteClean is DeepWrite with a constant given to the closure.
func DeepWriteClean() {
	b := &box{}
	o := &w3{}
	holdW(o, b, 2)
	o.a.a.f("c")
	lib.Sink(b.s)
}

func useW(o *w3, v string) { o.a.a.f(v) }

// DeepWriteUse is DeepWrite with the closure called by a helper.
func DeepWriteUse() {
	x := lib.Source() // @source(deepwriteuse)
	b := &box{}
	o := &w3{}
	holdW(o, b, 1)
	useW(o, x)
	lib.Sink(b.s) // @sink(deepwriteuse)
}

// DeepWriteUseClean is DeepWriteUse with a sink of another box.
func DeepWriteUseClean() {
	b, other := &box{}, &box{}
	o := &w3{}
	holdW(o, b, 1)
	useW(o, lib.Source())
	lib.Sink(other.s)
}

func (o *w3) emit(v string) { o.a.a.f(v) }

// DeepWriteMethod is DeepWrite with the closure called by a method.
func DeepWriteMethod() {
	x := lib.Source() // @source(deepwritemethod)
	b := &box{}
	o := &w3{}
	holdW(o, b, 1)
	o.emit(x)
	lib.Sink(b.s) // @sink(deepwritemethod)
}

// DeepWriteMethodClean is DeepWriteMethod with a sink of another box.
func DeepWriteMethodClean() {
	b, other := &box{}, &box{}
	o := &w3{}
	holdW(o, b, 1)
	o.emit(lib.Source())
	lib.Sink(other.s)
}
