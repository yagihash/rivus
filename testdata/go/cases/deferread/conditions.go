// What keeps a deferred closure from being said not to see a value.
package deferread

import "example.com/cases/lib"

// the write is on a way that never comes to the defer statement, nor from it
func OtherWayC(c bool) {
	var s string
	if c {
		s = lib.Source()
	} else {
		defer func() { lib.Sink(s) }() // @sink(none)
	}
}

// a conversion may panic
func ConvertF(a []int) {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(exitConvert)
	s = lib.Source()               // @source(exitConvert)
	_ = (*[4]int)(a)
	s = "k"
}

var keptAddr *string

// the address of a field through a nil pointer panics
func NilFieldAddrF(p *box) {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(exitFieldAddr)
	s = lib.Source()               // @source(exitFieldAddr)
	keptAddr = &p.v
	s = "k"
}

type closer interface{ Close() }

// a defer statement of a method of a nil interface panics
func DeferMethodF(i closer) {
	s := "x"
	defer func() { lib.Sink(s) }() // @sink(exitDeferMethod)
	s = lib.Source()               // @source(exitDeferMethod)
	defer i.Close()
	s = "k"
}
