// Package seqorder: three orders that the analysis does not follow (an element written in a loop, a defer in a loop, the order of a
// channel). The finding of a flow through them has the note on its path; no uncertainty of the whole program is made from the shape
// of the function (internal/taint/seqnotes_test.go). A function whose name ends in U is the shape, one that ends in N is not.
package seqorder

import "example.com/cases/lib"

func store(p *string, v string) { *p = v }

// the loop writes to the slice it ranges over
func RangeSliceU() {
	s := []string{"a", lib.Source()}
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = "k"
		}
		r += v
	}
	lib.Sink(r)
}

// the same for a pointer to an array
func RangeArrayPtrU() {
	a := [2]string{"a", lib.Source()}
	p := &a
	r := ""
	for i, v := range p {
		if i == 0 {
			a[1] = "k"
		}
		r += v
	}
	lib.Sink(r)
}

// the write is to another container
func RangeOtherN() {
	s := []string{"a", lib.Source()}
	o := make([]string, 2)
	r := ""
	for i, v := range s {
		o[i] = "k"
		r += v
	}
	lib.Sink(r)
	lib.Sink(o[0])
}

// no write in the loop
func RangeNoWriteN() {
	s := []string{"a", lib.Source()}
	r := ""
	for _, v := range s {
		r += v
	}
	lib.Sink(r)
}

// the write is after the loop
func RangeAfterN() {
	s := []string{"a", lib.Source()}
	r := ""
	for _, v := range s {
		r += v
	}
	s[1] = "k"
	lib.Sink(r)
}

// the deferred call reads the element by the index of the loop
func DeferLoopU(xs [2]string) string {
	var x string
	for i := 0; i < 2; i++ {
		defer store(&x, xs[i])
	}
	return x
}

// the defer is not in a loop
func DeferOutsideN(xs [2]string) {
	var x string
	defer store(&x, xs[1])
	lib.Sink(x)
}

// in a loop, but the argument does not change with it
func DeferSameN(v string) {
	var x string
	for i := 0; i < 2; i++ {
		defer store(&x, v)
	}
}

// two sends, then a receive
func ChanTwoU() {
	ch := make(chan string, 2)
	ch <- "a"
	ch <- lib.Source()
	lib.Sink(<-ch)
}

// one send
func ChanOneN() {
	ch := make(chan string, 2)
	ch <- lib.Source()
	lib.Sink(<-ch)
}

// two sends, to a channel other than the one received from
func ChanOtherN() {
	ch := make(chan string, 2)
	o := make(chan string, 2)
	o <- "a"
	o <- "b"
	ch <- lib.Source()
	lib.Sink(<-ch)
}

// each iteration writes the element it reads
func RangeSameIndexN() {
	s := []string{"a", lib.Source()}
	for i, v := range s {
		s[i] = v + "k"
	}
	lib.Sink(s[1])
}

// the same for a slice of numbers: the loop writes to the slice it ranges over.
// s[1] is replaced by c (30) in the first iteration, so the second iteration
// reads 30 and not the Source-derived length; the result is only printed
func RangeIntU() {
	s := []int{10, len(lib.Source())}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	println(r)
}

// a send after the receive does not change the value received
func ChanAfterN() {
	ch := make(chan string, 2)
	ch <- lib.Source()
	lib.Sink(<-ch)
	ch <- "b"
}

// the other send is in a branch that does not lead to the receive
func ChanOtherBranchN(c bool) {
	ch := make(chan string, 2)
	if c {
		ch <- lib.Source()
		lib.Sink(<-ch)
	} else {
		ch <- "b"
	}
}

// two sends in two branches, both lead to the receive: which one ran is not known
func ChanBranchU(c bool) {
	ch := make(chan string, 2)
	if c {
		ch <- lib.Source()
	} else {
		ch <- "b"
	}
	lib.Sink(<-ch)
}

// a send in a loop, before the receive
func ChanLoopU(n int) {
	ch := make(chan string, 2)
	for i := 0; i < n; i++ {
		ch <- lib.Source()
	}
	lib.Sink(<-ch)
}

// the receive is in the loop, and so is the send after it: the next iteration receives what an earlier send left
func ChanRecvLoopU(n int) {
	ch := make(chan string, 2)
	for i := 0; i < n; i++ {
		lib.Sink(<-ch)
		ch <- lib.Source()
	}
}

// range over an array that is a value: the loop goes over a copy, so the write in it is not read by the loop
func RangeArrayValueN() {
	a := [2]string{"a", lib.Source()}
	r := ""
	for i, v := range a {
		if i == 0 {
			a[1] = "k"
		}
		r += v
	}
	lib.Sink(r)
}

// one send, taken by a select (the other arm is the default)
func ChanSelectN() {
	ch := make(chan string, 1)
	ch <- lib.Source()
	r := ""
	select {
	case v := <-ch:
		r = v
	default:
	}
	lib.Sink(r)
}

// one send, then range over the channel
func ChanRangeN() {
	ch := make(chan string, 1)
	ch <- lib.Source()
	close(ch)
	r := ""
	for v := range ch {
		r += v
	}
	lib.Sink(r)
}

// the shape of the loops of the bench (uncertain_false_positive): the loop writes the element of the slice it ranges over, and
// the value read by the next iteration is the one it wrote
func RangeWriteNextU() {
	s := []string{lib.Source(), "b"}
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = v
		}
		r = v
	}
	lib.Sink(r)
}

// the same for an array behind a pointer
func RangeArrayPtrWriteNextU() {
	a := [2]string{lib.Source(), "b"}
	r := ""
	for i, v := range &a {
		if i == 0 {
			a[1] = v
		}
		r = v
	}
	lib.Sink(r)
}

// two sends to the channel, the second is received after the first
func ChanTwoRecvU() {
	ch := make(chan string, 2)
	ch <- lib.Source()
	ch <- "b"
	<-ch
	lib.Sink(<-ch)
}

// a send in a select and a send before it, to the same channel
func ChanSelectTwoU() {
	ch := make(chan string, 2)
	ch <- "b"
	select {
	case ch <- lib.Source():
	default:
	}
	lib.Sink(<-ch)
}

type namedArr [2]string

// range over a named array type that is a value: the same as RangeArrayValueN (the name of the type does not say that it is an array)
func RangeNamedArrayN() {
	a := namedArr{"a", lib.Source()}
	r := ""
	for i, v := range a {
		if i == 0 {
			a[1] = "k"
		}
		r += v
	}
	lib.Sink(r)
}

type namedChan chan string

// one send on a channel of a named channel type: the same as ChanOneN
func ChanNamedOneN() {
	ch := make(namedChan, 1)
	ch <- lib.Source()
	lib.Sink(<-ch)
}

var sharedG string

func setShared() { sharedG = lib.Source() }

// the callee of a `go` writes a package variable that the caller reads: the read is not ordered after the write
func GlobalGoU() {
	go setShared()
	lib.Sink(sharedG)
}
