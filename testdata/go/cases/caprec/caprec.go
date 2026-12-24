// Package caprec holds closures made in a recursion, whose steps of captured values count in the depth of a path
// (internal/taint/capcounted.go): the flows must stay. The recursion of walk goes through an interface.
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

// Once makes its closure outside a recursion: its steps do not count.
func Once() {
	x := lib.Source() // @source(once)
	f := func() string { return x }
	lib.Sink(f()) // @sink(once)
}
