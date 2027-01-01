// Package unfixed: flows through a place that an index or a pointer does not fix. A function whose name ends in U reads
// or writes such a place and has a note, one that ends in N does not.
package unfixed

import "example.com/cases/lib"

type item struct{ v string }

type node struct {
	v    string
	next *node
}

var n = 3

func SwapU() {
	s := []string{lib.Source(), "b"}
	s[0], s[1] = s[1], s[0]
	lib.SinkAny(s[1])
}

func SwapThroughTempU() {
	s := []item{{v: lib.Source()}, {v: "b"}}
	t := s[0]
	s[0] = s[1]
	s[1] = t
	lib.SinkAny(s[0].v)
}

func ReverseU() {
	s := []string{"a", "b", lib.Source()}
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
	lib.SinkAny(s[2])
}

func CopyOntoItselfU() {
	s := []string{lib.Source(), "b"}
	copy(s[1:], s)
	lib.SinkAny(s[0])
}

func AppendOntoItselfU() {
	s := []string{"a", lib.Source(), "c"}
	s = append(s[:0], s[1:]...)
	lib.SinkAny(s[1])
}

// Another array is written, copied and appended: its elements and those of s keep their places.
func OtherArrayN() {
	s := []string{lib.Source(), "b"}
	d := make([]string, 2)
	d[0] = s[1]
	copy(d, s)
	d = append(d, s...)
	s[1] = "x"
	lib.SinkAny(s[0])
}

func AppendValueN() {
	s := []string{lib.Source()}
	s = append(s, "b")
	lib.SinkAny(s[0])
}

func WalkedWriteU() {
	last := &node{v: "c"}
	head := &node{next: &node{next: last}}
	x := head
	for i := 0; i < n; i++ {
		x = x.next
	}
	x.v = lib.Source()
	lib.SinkAny(head.v)
}

// A pointer that is one of two, with no walk, is written.
func ChosenWriteN() {
	a, b := &node{}, &node{}
	x := a
	if n > 0 {
		x = b
	}
	x.v = lib.Source()
	lib.SinkAny(a.v)
}

// A loop that does not walk: the pointer is made again in each step.
func LoopNewN() {
	x := &node{}
	for i := 0; i < n; i++ {
		x = &node{}
	}
	x.v = lib.Source()
	lib.SinkAny(x.v)
}

// The walk goes through a pointer that is also taken as it is.
func WalkedThroughChoiceU() {
	head := &node{next: &node{}}
	x := head
	for i := 0; i < n; i++ {
		z := x
		if i > 1 {
			z = head
		}
		if i > 2 {
			x = z
		} else {
			x = z.next
		}
	}
	x.v = lib.Source()
	lib.SinkAny(head.v)
}

var other = "x"

// The value that is moved is one of two elements, and the one of the other array comes first.
func SwapThroughChoiceU() {
	o := []string{"q", "r"}
	s := []string{lib.Source(), "b"}
	var t string
	if n > 1 {
		t = o[1]
	} else {
		t = s[0]
	}
	s[0] = other
	s[1] = t
	lib.SinkAny(s[0])
}

type box struct {
	arr  [2]string
	next *box
}

// An element of an array in the node that the walking pointer is at is written.
func WalkedIndexWriteU() {
	head := &box{next: &box{}}
	x := head
	for i := 0; i < n; i++ {
		x = x.next
	}
	x.arr[0] = lib.Source()
	lib.SinkAny(head.arr[0])
}
