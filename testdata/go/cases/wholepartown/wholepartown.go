// Package wholepartown returns a part and, apart from it, 24 parts below that part, without recursion.
package wholepartown

import "example.com/cases/lib"

type Node struct {
	A, B string
	L    *Node
	C0   *Node
	C1   *Node
	C2   *Node
	C3   *Node
	C4   *Node
	C5   *Node
	C6   *Node
	C7   *Node
	C8   *Node
	C9   *Node
	C10  *Node
	C11  *Node
	C12  *Node
	C13  *Node
	C14  *Node
	C15  *Node
	C16  *Node
	C17  *Node
	C18  *Node
	C19  *Node
	C20  *Node
	C21  *Node
	C22  *Node
	C23  *Node
}

// Not a recursion: each part below L is one of its own, not L repeated.
func pick(n *Node, k int) *Node {
	switch k {
	case 0:
		return n.L
	case 1:
		return n.L.C0
	case 2:
		return n.L.C1
	case 3:
		return n.L.C2
	case 4:
		return n.L.C3
	case 5:
		return n.L.C4
	case 6:
		return n.L.C5
	case 7:
		return n.L.C6
	case 8:
		return n.L.C7
	case 9:
		return n.L.C8
	case 10:
		return n.L.C9
	case 11:
		return n.L.C10
	case 12:
		return n.L.C11
	case 13:
		return n.L.C12
	case 14:
		return n.L.C13
	case 15:
		return n.L.C14
	case 16:
		return n.L.C15
	case 17:
		return n.L.C16
	case 18:
		return n.L.C17
	case 19:
		return n.L.C18
	case 20:
		return n.L.C19
	case 21:
		return n.L.C20
	case 22:
		return n.L.C21
	case 23:
		return n.L.C22
	case 24:
		return n.L.C23
	}
	return n
}

func c3() {
	b := &Node{L: &Node{C3: &Node{A: lib.Source()}}} // @source(c3)
	lib.Sink(pick(b, 4).A)                           // @sink(c3)
}

func c9() {
	b := &Node{L: &Node{C9: &Node{A: lib.Source()}}} // @source(c9)
	lib.Sink(pick(b, 10).A)                          // @sink(c9)
}
