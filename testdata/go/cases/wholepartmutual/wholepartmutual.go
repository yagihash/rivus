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

// The same recursion going down in its result: find gives back its argument, and a child is taken of what comes back.

func findR(n *Node, k string) *Node {
	if n == nil || k == "" {
		return n
	}
	return stepR(n, k[1:])
}

func stepR(n *Node, k string) *Node {
	switch len(k) {
	case 0:
		return findR(n, k).C0
	case 1:
		return findR(n, k).C1
	case 2:
		return findR(n, k).C2
	}
	return n
}

func resultRootBody() {
	b := &Node{Body: lib.Source()} // @source(resultRoot)
	lib.Sink(stepR(b, "x").Body)   // @sink(resultRoot)
}

func resultRootName() {
	b := &Node{Body: lib.Source()} // @source(resultRootName)
	lib.Sink(stepR(b, "x").Name)   // @sink(none)
}

func resultChildName() {
	b := &Node{C1: &Node{Body: lib.Source()}} // @source(resultChildName)
	lib.Sink(stepR(b, "x").Name)              // @sink(none)
}

// And with the child picked by a function outside the cycle.

func findP(n *Node, k string) *Node {
	if n == nil || k == "" {
		return n
	}
	return stepP(n, k[1:])
}

func stepP(n *Node, k string) *Node { return child(findP(n, k), k) }

func child(n *Node, k string) *Node {
	switch len(k) {
	case 0:
		return n.C0
	case 1:
		return n.C1
	case 2:
		return n.C2
	}
	return n
}

func pickedRootBody() {
	b := &Node{Body: lib.Source()} // @source(pickedRoot)
	lib.Sink(stepP(b, "x").Body)   // @sink(pickedRoot)
}

func pickedRootName() {
	b := &Node{Body: lib.Source()} // @source(pickedRootName)
	lib.Sink(stepP(b, "x").Name)   // @sink(none)
}

func pickedChildName() {
	b := &Node{C1: &Node{Body: lib.Source()}} // @source(pickedChildName)
	lib.Sink(stepP(b, "x").Name)              // @sink(none)
}
