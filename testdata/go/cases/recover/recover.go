package recover

import "example.com/cases/lib"

// recover() returns the value of the panic of the function that defers the function that calls it (G18 C): the panic of
// that function itself, or one that a function it calls lets up. A recover() that a deferred function does not call
// directly returns nil (the Go spec), and so does one with no panic, or with the panic of another goroutine.

// --- the value flows ---

func direct(a string) (r string) {
	defer func() {
		r = recover().(string)
	}()
	panic(a)
}

func Direct() {
	x := lib.Source()   // @source(direct)
	lib.Sink(direct(x)) // @sink(direct)
}

func raise(a string) {
	panic(a)
}

func fromCallee(a string) (r string) {
	defer func() {
		r = recover().(string)
	}()
	raise(a)
	return ""
}

func FromCallee() {
	x := lib.Source()       // @source(callee)
	lib.Sink(fromCallee(x)) // @sink(callee)
}

func sinkRecovered() {
	if v := recover(); v != nil {
		lib.SinkAny(v) // @sink(named)
	}
}

func named(a string) {
	defer sinkRecovered()
	panic(a)
}

func Named() {
	named(lib.Source()) // @source(named)
}

func sinkInClosure(a string) {
	defer func() {
		lib.SinkAny(recover()) // @sink(closure)
	}()
	panic(a)
}

func SinkInClosure() {
	sinkInClosure(lib.Source()) // @source(closure)
}

// --- no flow ---

func tryRecover() any {
	return recover()
}

func indirect(a string) (r string) {
	defer func() {
		if v := tryRecover(); v != nil {
			r = v.(string)
		}
	}()
	panic(a)
}

func Indirect() {
	lib.Sink(indirect(lib.Source())) // @sink(none): the recover of tryRecover returns nil
}

func noPanic(a string) (r string) {
	defer func() {
		if v := recover(); v != nil {
			r = v.(string)
		}
	}()
	_ = a
	return ""
}

func NoPanic() {
	lib.Sink(noPanic(lib.Source())) // @sink(none): nothing panics
}

func otherGoroutine(a string) (r string) {
	defer func() {
		if v := recover(); v != nil {
			r = v.(string)
		}
	}()
	go func() {
		panic(a)
	}()
	return ""
}

func OtherGoroutine() {
	lib.Sink(otherGoroutine(lib.Source())) // @sink(none): the panic is of another goroutine
}

// --- the note stays: deferred where it is not seen ---

// Recoverer is exported: another package may defer it.
func Recoverer() {
	if v := recover(); v != nil { // @note(exported)
		lib.SinkAny(v) // @sink(none): no deferred call of it is seen
	}
}

func run(f func()) {
	defer f()
}

func Given() {
	run(func() {
		_ = recover() // @note(given)
	})
}

type mark struct{}

// rec is not exported, and no deferred call of it is read: it is given as a method value (and, below, as a method
// expression), so the mark is on the wrapper that go/ssa makes, and it is the method that the wrapper calls that recovers.
func (mark) rec() {
	_ = recover() // @note(given)
}

func GivenMethodValue() {
	run(mark{}.rec)
}

type mark2 struct{}

func (mark2) rec() {
	_ = recover() // @note(given)
}

func GivenMethodExpr() {
	f := mark2.rec
	run(func() { f(mark2{}) })
}

// --- recover that is nested: kept as it is (too many flows, none lost) ---

func recovered(a string) {
	defer func() { _ = recover() }()
	panic(a)
}

// recovered stops the panic: the recover of Nested gets nil, and the value does not reach it. The panic is not taken out of
// what a call lets up (OutThrow) where it is recovered, so the flow is still found: more than the truth, never less.
// Whether to take it out is a change of its own (a recover that is reached by one of two ways of a branch cannot be told
// by the summary).
func Nested() {
	defer func() {
		if v := recover(); v != nil {
			lib.SinkAny(v) // @sink(nested)
		}
	}()
	recovered(lib.Source()) // @source(nested)
}
