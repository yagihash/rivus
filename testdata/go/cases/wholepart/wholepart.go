// Package wholepart: a recursion that returns its parameter, a part of it, or what it returns for itself. The summary of such a
// function has the element of the whole parameter and that of the part for one output, and the part goes to another place of the
// result than the whole does: what is below n.L is at result.L.A by the whole and at result.A by the part.
package wholepart

import "example.com/cases/lib"

type Node struct {
	A, B string
	L    *Node
}

func pick(n *Node, k int) *Node {
	switch {
	case k == 0:
		return n
	case k == 1:
		return n.L
	}
	return pick(n, k-1)
}

// partF reads what the part gives.
func partF() {
	b := &Node{L: &Node{A: lib.Source()}} // @source(part)
	lib.Sink(pick(b, 1).A)                // @sink(part)
}

// wholeF reads what the whole gives.
func wholeF() {
	b := &Node{L: &Node{A: lib.Source()}} // @source(whole)
	lib.Sink(pick(b, 0).L.A)              // @sink(whole)
}

// otherC reads a field that nothing was written to.
func otherC() {
	b := &Node{L: &Node{A: lib.Source()}} // @source(other)
	lib.Sink(pick(b, 1).B)                // @sink(none)
}
