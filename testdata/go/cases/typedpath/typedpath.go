// Package typedpath: places below a type that holds itself, which the depth cuts, and a type declared in a function under the
// name of a type of the package. The walk of the copies asks about a path only as far as the declared types allow it; none of
// these flows is lost to that, and the other fields stay clean.
package typedpath

import "example.com/cases/lib"

type node struct {
	next *node
	kids []*node
	m    map[string]*node
	a, b string
}

func chain() *node {
	n := &node{}
	c := n
	for range 7 {
		c.next = &node{kids: []*node{{m: map[string]*node{"k": {}}}}}
		c = c.next
	}
	return n
}

func deep() {
	n := chain()
	n.next.next.next.next.kids[0].a = lib.Source() // @source(deep)
	lib.Sink(n.next.next.next.next.kids[0].a)      // @sink(deep)
}

func fill(n *node, s string) { n.next.next.next.next.kids[0].a = s }

func show(n *node) {
	lib.Sink(n.next.next.next.next.kids[0].a) // @sink(split)
}

func split() {
	n := chain()
	fill(n, lib.Source()) // @source(split)
	show(n)
}

func copied() {
	n := chain()
	c := *n.next.next.next.next
	c.kids[0].a = lib.Source()                // @source(copied)
	lib.Sink(n.next.next.next.next.kids[0].a) // @sink(copied)
}

func otherFields() {
	n := chain()
	n.next.next.next.next.next.a = lib.Source() // @source(other)
	lib.Sink(n.next.b)                          // @sink(none)
	lib.Sink(n.kids[0].b)                       // @sink(none)
}

type value struct{ v string }

type pair struct{ a string }

// The local pair is another type than the pair above: it has a field b that the other does not.
func localName() {
	type pair struct{ b *value }
	t := &value{}
	h := pair{b: t}
	g := h
	g.b.v = lib.Source() // @source(local)
	lib.Sink(t.v)        // @sink(local)
}
