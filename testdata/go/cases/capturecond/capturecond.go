// Package capturecond holds closures whose condition is on a value they captured, or that gives a captured value to a
// call: the value the call applies the closure with has no instruction, and the provenance of the condition says that
// it was not followed.
package capturecond

import "example.com/cases/lib"

func run(s string) {
	lib.Sink(s) // @sink(x)
}

func Flag(id string, flag bool) {
	fetch := func() string {
		if flag {
			return lib.Source() // @source(x)
		}
		return id
	}
	func() { run(fetch()) }()
}

func Switched(id string, v any) {
	fetch := func() string {
		switch v.(type) {
		case int:
			return lib.Source() // @source(x)
		}
		return id
	}
	func() { run(fetch()) }()
}

func Two(id string, a, b int) {
	fetch := func() string {
		if a == b {
			return lib.Source() // @source(x)
		}
		return id
	}
	func() { run(fetch()) }()
}

func spawn(f func() string) {
	done := make(chan struct{})
	go func() {
		run(f())
		close(done)
	}()
	<-done
}

func Given(id string, flag bool) {
	spawn(func() string {
		if flag {
			return lib.Source() // @source(x)
		}
		return id
	})
}

func Main(n int) {
	Flag(lib.Source(), n > 2)  // @source(x)
	Switched(lib.Source(), n)  // @source(x)
	Two(lib.Source(), n, 2)    // @source(x)
	Given(lib.Source(), n > 2) // @source(x)
}

// Element gives a callback the elements of a list through a library call: the value that fills the parameter has no
// instruction either.
func Element(id string) {
	list := []any{id}
	run(lib.Pick(list, func(v any) string {
		if _, ok := v.(int); ok {
			return lib.Source() // @source(x)
		}
		return id
	}))
}

func Elements() {
	Element(lib.Source()) // @source(x)
}
