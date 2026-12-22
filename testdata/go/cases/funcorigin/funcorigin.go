// Package funcorigin holds a wrapper that returns a closure calling the function it was given. The candidates of that call
// are narrowed only when the origin of the function value is known to the end. Where it is not (the value goes through a
// field, a global, a channel, a map, an interface or a pointer), every candidate stays: a write that the narrowing did not
// follow would be a missed flow.
package funcorigin

import "example.com/cases/lib"

type handler func(string)

func wrap(next handler) handler { return func(r string) { next(r) } }

// Each caller gives its own function: the call in wrap's closure reaches only that one.
func keepA(r string) { lib.Sink(r) } // @sink(keepA)
func keepB(r string) { lib.Sink(r) } // @sink(keepB)

func CallerA() {
	wrap(keepA)(lib.Source()) // @source(keepA)
}

func CallerB() {
	wrap(wrap(keepB))(lib.Source()) // @source(keepB)
}

type holder struct{ h handler }

type keeper struct{ x *holder }

func set(k keeper, h handler) { k.x.h = h }

func first(r string)  { lib.Sink("") }
func second(r string) { lib.Sink(r) } // @sink(second)

// A write through another holder of the same object: the function that is called is the one written last.
func TwoHolders() {
	x := &holder{first}
	k := keeper{x}
	set(k, second)
	wrap(x.h)(lib.Source()) // @source(second)
}

var current handler

func setCurrent() { current = viaGlobal }

func viaGlobal(r string) { lib.Sink(r) } // @sink(global)

func Global() {
	setCurrent()
	wrap(current)(lib.Source()) // @source(global)
}

func viaChan(r string) { lib.Sink(r) } // @sink(chan)

func Chan() {
	c := make(chan handler, 1)
	c <- viaChan
	wrap(<-c)(lib.Source()) // @source(chan)
}

func viaMap(r string) { lib.Sink(r) } // @sink(map)

func Map() {
	m := map[string]handler{}
	m["k"] = viaMap
	wrap(m["k"])(lib.Source()) // @source(map)
}

func viaPointer(r string) { lib.Sink(r) } // @sink(pointer)

func put(p *handler) { *p = viaPointer }

func Pointer() {
	var h handler
	put(&h)
	wrap(h)(lib.Source()) // @source(pointer)
}

func viaRewrite(r string) { lib.Sink(r) } // @sink(rewrite)

// A closure that writes to the variable another value is read from.
func Rewrite() {
	var h handler
	g := func() { h = viaRewrite }
	g()
	wrap(h)(lib.Source()) // @source(rewrite)
}
