// Package kindtagslot: where reflection can put a value into an interface, it can put there a changed copy of what the
// interface holds. It is apart from kindtag, where it would take the tags of every type that an interface holds.
package main

import (
	"reflect"

	"example.com/cases/lib"
)

// changed is a copy of x with another kind.
func changed(x reflect.Value) reflect.Value {
	n := reflect.New(x.Type()).Elem()
	n.Set(x)
	n.Field(0).SetInt(2)
	return n
}

func replace(slot reflect.Value) { slot.Set(changed(slot.Elem())) }

type fieldFrame struct {
	Kind int
	T    string
}

type fieldConn struct{ A any }

func AnyFieldF() {
	c := &fieldConn{A: fieldFrame{Kind: 1, T: lib.Source()}}
	replace(reflect.ValueOf(c).Elem().Field(0))
	f := c.A.(fieldFrame)
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

type pointerFrame struct {
	Kind int
	T    string
}

func AnyPointerF() {
	c := any(pointerFrame{Kind: 1, T: lib.Source()})
	replace(reflect.ValueOf(&c).Elem())
	f := c.(pointerFrame)
	switch f.Kind {
	case 1:
	case 2:
		lib.Sink(f.T)
	}
}

func GivenKinds(f fieldFrame, g pointerFrame) bool { return f.Kind == 1 || g.Kind == 1 }

func main() {}
