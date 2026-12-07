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
