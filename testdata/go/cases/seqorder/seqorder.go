// Package seqorder: three orders that the analysis does not follow, and where it says so (an uncertainty of the whole program,
// at the instruction). A function whose name ends in U has the uncertainty; one that ends in N has none.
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
