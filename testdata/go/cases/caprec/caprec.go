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
