// Package chanptr: a channel holds what is sent on it, so a pointer or a channel that goes through a channel is still the
// same object. A function whose name ends in F has a flow from its source (the source is in it or in a closure of it) that
// is found, and one that ends in C has none.
package chanptr

import "example.com/cases/lib"

// a channel that is sent on a channel, and written to by the goroutine that receives it
func OfChanF() {
	a, b := make(chan string, 1), make(chan string, 1)
	cc := make(chan chan string)
	done := make(chan struct{})
	go func() {
		c := <-cc
		c <- lib.Source()
		close(done)
	}()
	b <- "b"
	cc <- a
	<-done
	lib.SinkAny(<-a)
}

// the other channel is read
func OfChanC() {
	a, b := make(chan string, 1), make(chan string, 1)
	cc := make(chan chan string)
	done := make(chan struct{})
	go func() {
		c := <-cc
		c <- lib.Source()
		close(done)
	}()
	b <- "b"
	cc <- a
	<-done
	lib.SinkAny(<-b)
}

type req struct {
	s, t  string
	reply chan string
}

// a request that carries the channel to answer on
func ReplyF() {
	q := make(chan req)
	reply := make(chan string)
	go func() {
		r := <-q
		r.reply <- r.s
	}()
	q <- req{lib.Source(), "t", reply}
	lib.SinkAny(<-reply)
}

// the answer is the other field
func ReplyC() {
	q := make(chan req)
	reply := make(chan string)
	go func() {
		r := <-q
		r.reply <- r.s
	}()
	q <- req{"s", lib.Source(), reply}
	lib.SinkAny(<-reply)
}

func PointerF() {
	var v string
	cc := make(chan *string, 1)
	cc <- &v
	p := <-cc
	*p = lib.Source()
	lib.SinkAny(v)
}

func PointerC() {
	var v, w string
	cc := make(chan *string, 1)
	cc <- &w
	p := <-cc
	*p = lib.Source()
	lib.SinkAny(v)
}

func fill(cc chan *string) {
	p := <-cc
	*p = lib.Source()
}

// the receiver is a function that is given the channel
func fillF() {
	var v string
	cc := make(chan *string, 1)
	cc <- &v
	fill(cc)
	lib.SinkAny(v)
}

func SelectF() {
	var v string
	cc := make(chan *string, 1)
	select {
	case cc <- &v:
	}
	select {
	case p := <-cc:
		*p = lib.Source()
	}
	lib.SinkAny(v)
}

func RangeF() {
	a := make(chan string, 1)
	cc := make(chan chan string, 1)
	cc <- a
	close(cc)
	for c := range cc {
		c <- lib.Source()
	}
	lib.SinkAny(<-a)
}

type target struct {
	s string
	p *string
}

var index = 0

// a closure that captures a container of structs writes through the pointer of a copy of an element
func CapturedCopyF() {
	var v string
	q := make([]target, 1)
	q[index] = target{lib.Source(), &v}
	func() {
		r := q[index]
		*r.p = r.s
	}()
	lib.SinkAny(v)
}

func CapturedCopyC() {
	var v, w string
	q := make([]target, 1)
	q[index] = target{lib.Source(), &w}
	func() {
		r := q[index]
		*r.p = r.s
	}()
	lib.SinkAny(v)
}
