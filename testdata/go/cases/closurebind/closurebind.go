// Package closurebind holds closures that are made and called in one function, but reach the call through a φ, a
// slice, a map or a channel: the values they captured are the ones of that function.
package closurebind

import "example.com/cases/lib"

// A closure chosen by a branch.
func Cond(c bool) {
	x := lib.Source() // @source(cond)
	f := func() string { return "constant" }
	if c {
		f = func() string { return x }
	}
	lib.Sink(f()) // @sink(cond)
}

// The same shape, the closure that is called does not capture the source.
func CondOther(c bool) {
	x := lib.Source()
	f := func() string { return "constant" }
	if c {
		f = func() string { return "other" }
	}
	_ = x
	lib.Sink(f())
}

// A closure kept in a slice and called from it.
func Slice() {
	x := lib.Source() // @source(slice)
	fs := []func() string{func() string { return x }}
	lib.Sink(fs[0]()) // @sink(slice)
}

// A closure kept in a map.
func Map() {
	x := lib.Source() // @source(map)
	m := map[string]func() string{"k": func() string { return x }}
	lib.Sink(m["k"]()) // @sink(map)
}

// A closure sent over a channel.
func Chan() {
	x := lib.Source() // @source(chan)
	ch := make(chan func() string, 1)
	ch <- func() string { return x }
	g := <-ch
	lib.Sink(g()) // @sink(chan)
}

// A closure made in a loop (the variable of each turn), kept in a slice.
func Loop() {
	var fs []func() string
	for i := 0; i < 2; i++ {
		x := lib.Source() // @source(loop)
		fs = append(fs, func() string { return x })
	}
	lib.Sink(fs[0]()) // @sink(loop)
}

// The closure is kept in a slice and called from it; no other call of a function value has its type, so every call that
// may reach it binds what it captured (no assumed_call at the place it is made).
func Covered() {
	x := lib.Source() // @source(covered)
	fs := []func(int8) string{func(int8) string { return x }}
	lib.Sink(fs[0](1)) // @sink(covered)
}

func callIt(f func(uint8) string) string { return f(0) }

// The closure is given to another function, which calls it: what it captured is carried by the closure value
// (capcells.go), and the call there binds it.
func Given() {
	x := lib.Source()                                 // @source(given)
	lib.Sink(callIt(func(uint8) string { return x })) // @sink(given)
}

func callFirst(fs []func(int16) string) string { return fs[0](0) }

// The closure is put in a slice that is given to another function, which calls it: the call is not seen from here.
func SliceGiven() {
	x := lib.Source()                                                          // @source(slice-given)
	lib.Sink(callFirst([]func(int16) string{func(int16) string { return x }})) // @sink(slice-given)
}

func callReceived(ch chan func(int32) string) string {
	f := <-ch
	return f(0)
}

// The closure is sent over a channel that another function receives from: it is called there.
func ChanGiven() {
	x := lib.Source() // @source(chan-given)
	ch := make(chan func(int32) string, 1)
	ch <- func(int32) string { return x }
	lib.Sink(callReceived(ch)) // @sink(chan-given)
}

// The same, received and called in a goroutine.
func ChanGoroutine() {
	x := lib.Source() // @source(chan-goroutine)
	ch := make(chan func(int64) string, 1)
	ch <- func(int64) string { return x }
	go func() {
		f := <-ch
		lib.Sink(f(0)) // @sink(chan-goroutine)
	}()
}

var kept []func(uint) string

// The closure is written to a global: it is called where it is not seen.
func WrittenToGlobal() {
	x := lib.Source()
	kept = append(kept, func(uint) string { return x })
	_ = kept[0](0)
}

func makeFns() []func(uint16) string {
	x := lib.Source()
	fs := []func(uint16) string{func(uint16) string { return x }}
	_ = fs[0](0)
	return fs
}

// The container with the closure is returned: it is called where it is not seen.
func ReturnedContainer() []func(uint16) string { return makeFns() }

func fill(fs []func(uint32) string) {}

// A container that was made here is given to a function that may write to or read it.
func GivenToCall() {
	x := lib.Source()
	fs := []func(uint32) string{func(uint32) string { return x }}
	fill(fs)
	_ = fs[0](0)
}

// A container that came in as a parameter: the closure goes out with it.
func IntoParameter(fs []func(uint64) string) {
	x := lib.Source()
	fs[0] = func(uint64) string { return x }
	_ = fs[0](0)
}

// Closures kept in a slice that is made here, and called in a range: every call is seen, and nothing leaves.
func Ranged() {
	var fs []func(bool) string
	for i := 0; i < 3; i++ {
		x := lib.Source()
		fs = append(fs, func(bool) string { return x })
	}
	for _, f := range fs {
		_ = f(true)
	}
}
