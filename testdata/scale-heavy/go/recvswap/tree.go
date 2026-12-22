package main

import "strings"

type Node struct {
	kids []*Node
	s    int
	l    []int
}

func (n *Node) put(a, b int, steps int) {
	for i := 0; i < steps; i++ {
		n.s = a
		n.l = append(n.l, b)
		if len(n.kids) == 0 {
			return
		}
		n = n.kids[0]
	}
}

func build(nodes int) []*Node {
	spine := []*Node{{}}
	for i := 0; i < nodes; i++ {
		spine[i].kids = []*Node{{}, {}}
		spine = append(spine, spine[i].kids[0])
	}
	return spine
}

func sum(l []int) (t int) {
	for _, v := range l {
		t += v
	}
	return t
}

type NodeS struct {
	kids []*NodeS
	s    string
	l    []string
}

func (n *NodeS) put(a, b string, steps int) {
	for i := 0; i < steps; i++ {
		n.s = a
		n.l = append(n.l, b)
		if len(n.kids) == 0 {
			return
		}
		n = n.kids[0]
	}
}

func s_build(nodes int) []*NodeS {
	spine := []*NodeS{{}}
	for i := 0; i < nodes; i++ {
		spine[i].kids = []*NodeS{{}, {}}
		spine = append(spine, spine[i].kids[0])
	}
	return spine
}

func s_sum(l []string) string { return strings.Join(l, "") }
