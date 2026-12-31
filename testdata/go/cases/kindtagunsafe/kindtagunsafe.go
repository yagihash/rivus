// Package main of the case: a program that asks reflect for what writes through an unexported field gives up the tags of
// the types that an interface holds (internal/taint/kindtag.go).
package main

import (
	"reflect"
	"unsafe"

	"example.com/cases/lib"
)

type frame struct {
	Kind int
	T    string
}

type conn struct{ in chan frame }

func main() {}

func UnsafeAddrF() {
	c := &conn{in: make(chan frame, 2)}
	c.in <- frame{Kind: 1, T: lib.Source()}
	v := reflect.ValueOf(c).Elem().Field(0)
	_ = *(*chan int)(unsafe.Pointer(v.UnsafeAddr()))
	f := <-c.in
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}
