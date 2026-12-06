// Package nilselect: the case of a select on a channel that is nil in the function (declared, never assigned, address
// never taken, not captured) is never chosen. A function whose name ends in F has a flow, one that ends in C has none.
package nilselect

import "example.com/cases/lib"

// the receive on a nil channel is never ready: the body does not run
func NilRecvC() {
	var none chan string
	ch := make(chan string, 1)
	ch <- "x"
	r := ""
	select {
	case v := <-none:
		r = v + lib.Source()
	case v := <-ch:
		r = v
	}
	lib.SinkAny(r)
}

// the pair: the source is in the body of the case that can run
func OtherRecvF() {
	var none chan string
	ch := make(chan string, 1)
	ch <- "x"
	r := ""
	select {
	case v := <-none:
		r = v
	case v := <-ch:
		r = v + lib.Source()
	}
	lib.SinkAny(r)
}

// the channel is assigned: it may be non-nil
func AssignedF(c chan string) {
	var none chan string
	if c != nil {
		none = c
	}
	ch := make(chan string, 1)
	ch <- "x"
	r := ""
	select {
	case v := <-none:
		r = v + lib.Source()
	case v := <-ch:
		r = v
	}
	lib.SinkAny(r)
}

// the address is taken
func AddrF() {
	var none chan string
	p := &none
	*p = make(chan string, 1)
	r := ""
	select {
	case v := <-none:
		r = v + lib.Source()
	default:
	}
	lib.SinkAny(r)
}

// a nil channel and a default
func NilDefaultC() {
	var none chan string
	r := ""
	select {
	case v := <-none:
		r = v + lib.Source()
	default:
	}
	lib.SinkAny(r)
}
