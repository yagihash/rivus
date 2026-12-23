// Package wholepartwide: the recursion of wholepart with more parts than one output holds (maxOutElems): the parts are
// merged into the whole, which then has no shape and absorbs them, and the rounds end.
package wholepartwide

import "example.com/cases/lib"

type Node struct {
	A, B                                                                                                                   string
	C0, C1, C2, C3, C4, C5, C6, C7, C8, C9, C10, C11, C12, C13, C14, C15, C16, C17, C18, C19, C20, C21, C22, C23, C24, C25 *Node
}

func pick(n *Node, k int) *Node {
	switch {
	case k == 0:
		return n
	case k == 1:
		return n.C0
	case k == 2:
		return n.C1
	case k == 3:
		return n.C2
	case k == 4:
		return n.C3
	case k == 5:
		return n.C4
	case k == 6:
		return n.C5
	case k == 7:
		return n.C6
	case k == 8:
		return n.C7
	case k == 9:
		return n.C8
	case k == 10:
		return n.C9
	case k == 11:
		return n.C10
	case k == 12:
		return n.C11
	case k == 13:
		return n.C12
	case k == 14:
		return n.C13
	case k == 15:
		return n.C14
	case k == 16:
		return n.C15
	case k == 17:
		return n.C16
	case k == 18:
		return n.C17
	case k == 19:
		return n.C18
	case k == 20:
		return n.C19
	case k == 21:
		return n.C20
	case k == 22:
		return n.C21
	case k == 23:
		return n.C22
	case k == 24:
		return n.C23
	case k == 25:
		return n.C24
	case k == 26:
		return n.C25
	}
	return pick(n, k-1)
}

// partF reads what a part gives.
func partF() {
	b := &Node{C3: &Node{A: lib.Source()}} // @source(part)
	lib.Sink(pick(b, 4).A)                 // @sink(part)
}
