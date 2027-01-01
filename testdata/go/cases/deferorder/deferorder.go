// Package deferorder: deferred calls run in the reverse of the order of their defer statements, so a deferred closure does
// not see what a call deferred before it writes. In each pair of markers a finding is expected; a Source with no marker
// says that its value must not arrive.
package deferorder

import "example.com/cases/lib"

type pair struct{ a, b string }

type obj struct{ a string }

func Before() {
	x := lib.Source()
	s := "k"
	defer func() { s = x }() // runs last
	defer func() { lib.Sink(s) }()
	defer func() { s = "y" }()
}

func After() {
	y := lib.Source() // @source(after)
	s := "k"
	defer func() { s = "x" }()
	defer func() { lib.Sink(s) }() // @sink(after)
	defer func() { s = y }()
}

func fields(x, y string) {
	var p pair
	defer func() { p.a = x }()
	defer func() { lib.Sink(p.a) }() // @sink(fields)
	defer func() { p.a = y }()
}

func FieldsBefore() {
	fields(lib.Source(), "k")
}

func FieldsAfter() {
	v := lib.Source() // @source(fields)
	fields("k", v)
}

func before(x string) {
	s := "k"
	defer func() { s = x }()
	defer func() { use(s) }()
}

func use(s string) {
	lib.Sink(s) // @sink(helper)
}

func after(x string) {
	s := "k"
	defer func() { use(s) }()
	defer func() { s = x }()
}

func HelperBefore() {
	before(lib.Source())
}

func HelperAfter() {
	v := lib.Source() // @source(helper)
	after(v)
}

func WriterInBranch(b bool) {
	x := lib.Source()
	s := "k"
	if b {
		defer func() { s = x }() // still runs after the reader
	}
	defer func() { lib.Sink(s) }()
}

func LaterWriterInBranch(b bool) {
	x := lib.Source() // @source(branch)
	s := "k"
	defer func() { lib.Sink(s) }() // @sink(branch)
	if b {
		defer func() { s = x }()
	}
}

func Loop() {
	x := lib.Source() // @source(loop)
	s := "k"
	for range 2 {
		defer func() { s = x }()       // of the second round: runs before the reader of the first
		defer func() { lib.Sink(s) }() // @sink(loop)
	}
}

func BodyWrite() {
	s := lib.Source() // @source(body)
	defer func() { s = "k" }()
	defer func() { lib.Sink(s) }() // @sink(body)
}

func WriterAlsoCalled() {
	x := lib.Source() // @source(called)
	s := "k"
	f := func() { s = x }
	defer f()
	defer func() { lib.Sink(s) }() // @sink(called)
	f()
}

func GoWrite() {
	x := lib.Source() // @source(go)
	s := "k"
	go func() { s = x }()
	defer func() { s = "y" }()
	defer func() { lib.Sink(s) }() // @sink(go)
}

func AddressPassed() {
	x := lib.Source() // @source(addr)
	s := "k"
	hold(&s)
	defer func() { s = x }()
	defer func() { lib.Sink(s) }() // @sink(addr)
}

func hold(p *string) {
	held = p
}

var held *string

func ReadInGoroutine() {
	x := lib.Source() // @source(reader)
	s := "k"
	defer func() { s = x }()
	defer func() {
		go func() { lib.Sink(s) }() // @sink(reader)
	}()
}

func SharedElements(s []string) {
	x := lib.Source() // @source(shared)
	defer func() { s[0] = x }()
	defer func() { go all(s) }()
}

func all(s []string) {
	lib.Sink(s[0]) // @sink(shared)
}

func namedResult(x string) (s string) {
	defer func() { s = x }()
	defer func() { _ = s }()
	return "k"
}

func Returned() {
	v := lib.Source()        // @source(result)
	lib.Sink(namedResult(v)) // @sink(result)
}

func recovered(x string) (s string) {
	defer func() {
		recover()
		s = x
	}()
	defer func() { _ = s }()
	panic("p")
}

func Recovered() {
	v := lib.Source()      // @source(recover)
	lib.Sink(recovered(v)) // @sink(recover)
}

func LaterMaySkip(b bool) {
	s := lib.Source()              // @source(skip)
	defer func() { lib.Sink(s) }() // @sink(skip)
	defer func() {
		if b {
			s = "k"
		}
	}()
}

func LaterMayPanic(may func()) {
	s := lib.Source()              // @source(panic)
	defer func() { lib.Sink(s) }() // @sink(panic)
	defer func() {
		may()
		s = "k"
	}()
}

// What is below a pointer the variable holds is kept: what is pointed to may be shared (here, were the slice not nil, an
// append could write into the array that the goroutine reads).
func Appended() {
	x := lib.Source() // @source(below)
	var s []string
	defer func() { s = append(s, x) }()
	defer func() { go first(s) }()
}

func first(s []string) { lib.Sink(s[:1][0]) } // @sink(below)
