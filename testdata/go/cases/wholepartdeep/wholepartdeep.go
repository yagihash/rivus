// Package wholepartdeep: a recursion that returns its parameter, a part of it and a part below that part. The lowest part
// goes further down than the other one, as a part that the recursion makes does, but the code wrote it: what is below
// n.L.C is at result.Body by it.
package wholepartdeep

import "example.com/cases/lib"

type Node struct {
	Name, Body string
	L, C       *Node
}

func pick(n *Node, k int) *Node {
	switch k {
	case 0:
		return n
	case 1:
		return n.L
	case 2:
		return n.L.C
	}
	return pick(n, k-100)
}

func deepF() {
	b := &Node{L: &Node{C: &Node{Body: lib.Source()}}} // @source(deep)
	lib.Sink(pick(b, 2).Body)                          // @sink(deep)
}

func wholeF() {
	b := &Node{L: &Node{C: &Node{Body: lib.Source()}}} // @source(whole)
	lib.Sink(pick(b, 0).L.C.Body)                      // @sink(whole)
}

func otherName() {
	b := &Node{L: &Node{C: &Node{Body: lib.Source()}}} // @source(other)
	lib.Sink(pick(b, 2).Name)                          // @sink(none)
}
