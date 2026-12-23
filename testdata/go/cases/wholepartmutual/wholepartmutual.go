// Package wholepartmutual: two functions that call each other and go down three children. The parts that the recursion
// makes meet again in step, where they pass the limit of an output: merged into the whole, the body would reach every
// name. The .Name sinks call step, not find: only the output of step passes the limit.
package wholepartmutual

import "example.com/cases/lib"

type Node struct {
	Name, Body string
	C0, C1, C2 *Node
}

func find(n *Node, k string) *Node {
	if n == nil || n.Name == k {
		return n
	}
	return step(n, k)
}

func step(n *Node, k string) *Node {
	switch len(k) {
	case 0:
		return find(n.C0, k)
	case 1:
		return find(n.C1, k)
	case 2:
		return find(n.C2, k)
	}
	return n
}

func rootBody() {
	b := &Node{Body: lib.Source()} // @source(root)
	lib.Sink(step(b, "x").Body)    // @sink(root)
}

func childBody() {
	b := &Node{C1: &Node{Body: lib.Source()}} // @source(child)
	lib.Sink(step(b, "x").Body)               // @sink(child)
}

func grandchildBody() {
	b := &Node{C1: &Node{C2: &Node{Body: lib.Source()}}} // @source(grandchild)
	lib.Sink(step(b, "x").Body)                          // @sink(grandchild)
}

func rootName() {
	b := &Node{Body: lib.Source()} // @source(rootName)
	lib.Sink(step(b, "x").Name)    // @sink(none)
}

func childName() {
	b := &Node{C1: &Node{Body: lib.Source()}} // @source(childName)
	lib.Sink(step(b, "x").Name)               // @sink(none)
}

func grandchildName() {
	b := &Node{C1: &Node{C2: &Node{Body: lib.Source()}}} // @source(grandchildName)
	lib.Sink(step(b, "x").Name)                          // @sink(none)
}

func fiveName() {
	b := &Node{C0: &Node{C1: &Node{C2: &Node{C0: &Node{C1: &Node{Body: lib.Source()}}}}}} // @source(fiveName)
	lib.Sink(step(b, "x").Name)                                                           // @sink(none)
}
