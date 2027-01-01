// Package chanrecvdest: a write through a type assertion of a received value keeps its note (`// @note` on the line of the
// write), whatever of the channel is followed: a goroutine or a callee may send on it too. `// @found` is on the line of the
// source of a finding.
package chanrecvdest

import "example.com/cases/lib"

type obj struct{ v string }

func send(c chan any, o *obj) { c <- o }

func sentHere() {
	o := &obj{}
	c := make(chan any, 1)
	c <- o
	(<-c).(*obj).v = lib.Source() // @note
	lib.Sink(o.v)
}

func sentByGoroutine() {
	o := &obj{}
	c := make(chan any, 1)
	go func() { c <- o }()
	(<-c).(*obj).v = lib.Source() // @note
	lib.Sink(o.v)
}

func sentByCallee() {
	o := &obj{}
	c := make(chan any, 1)
	send(c, o)
	(<-c).(*obj).v = lib.Source() // @note
	lib.Sink(o.v)
}

func partlyKnown(x *obj) {
	o := &obj{}
	c := make(chan any, 2)
	c <- x
	go func() { c <- o }()
	p := <-c
	p.(*obj).v = lib.Source() // @note
	lib.Sink(o.v)
}

func movedOn() {
	o := &obj{}
	c, d := make(chan any, 1), make(chan any, 1)
	c <- o
	d <- <-c
	(<-d).(*obj).v = lib.Source() // @note
	lib.Sink(o.v)
}
