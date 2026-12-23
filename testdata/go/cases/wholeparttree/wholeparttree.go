// Package wholeparttree: a search in a ternary tree returns its parameter or what it returns for one of its children. Its
// parts would grow from round to round (Lo, Lo.Eq, Lo.Eq.Hi, ...) until there are too many to keep and they are merged
// with the whole into one without a shape, which reads any field of the argument into any field of the result.
package wholeparttree

import "example.com/cases/lib"

type Node struct {
	Name, Body string
	Lo, Eq, Hi *Node
}

func find(n *Node, k string) *Node {
	switch {
	case n == nil || n.Name == k:
		return n
	case k < n.Name:
		return find(n.Lo, k)
	case k > n.Name:
		return find(n.Hi, k)
	}
	return find(n.Eq, k[1:])
}

func rootF() {
	b := &Node{Body: lib.Source()} // @source(root)
	lib.Sink(find(b, "x").Body)    // @sink(root)
}

func rootName() {
	b := &Node{Body: lib.Source()} // @source(rootname)
	lib.Sink(find(b, "x").Name)    // @sink(none)
}

func childF() {
	b := &Node{Eq: &Node{Body: lib.Source()}} // @source(child)
	lib.Sink(find(b, "x").Body)               // @sink(child)
}

func childName() {
	b := &Node{Eq: &Node{Body: lib.Source()}} // @source(childname)
	lib.Sink(find(b, "x").Name)               // @sink(none)
}
