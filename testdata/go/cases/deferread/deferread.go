// Package deferread: a deferred call runs when the function returns, so what it reads from a variable that its closure
// captured is what the defer statement sees and whatever is written after the statement.
package deferread

import (
	"errors"

	"example.com/cases/lib"
)

type obj struct{ a string }

func WrittenLater() {
	s := "a"
	defer func() { lib.Sink(s) }() // @sink(later)
	s = lib.Source()               // @source(later)
}

func EarlyReturn(b bool) {
	s := "a"
	defer func() { lib.Sink(s) }() // @sink(cond)
	if b {
		return
	}
	s = lib.Source() // @source(cond)
}

func Panics() {
	s := "a"
	defer func() { lib.Sink(s) }() // @sink(panics)
	s = lib.Source()               // @source(panics)
	panic("x")
}

func InLoop() {
	for range 2 {
		s := "a"
		defer func() { lib.Sink(s) }() // @sink(loop)
		s = lib.Source()               // @source(loop)
	}
}

func namedResult() (r string) {
	x := "a"
	defer func() { r = x }()
	x = lib.Source() // @source(result)
	return "b"
}

func NamedResult() {
	lib.Sink(namedResult()) // @sink(result)
}

func fail(s string) error { return errors.New(s) }

func LastError() {
	var err error
	defer func() {
		if err != nil {
			lib.Sink(err.Error()) // @sink(err)
		}
	}()
	err = fail(lib.Source()) // @source(err)
}

func Field() {
	var o obj
	defer func() { lib.Sink(o.a) }() // @sink(field)
	o.a = lib.Source()               // @source(field)
}

func NamedClosure() {
	s := "a"
	f := func() { lib.Sink(s) } // @sink(named)
	defer f()
	s = lib.Source() // @source(named)
}

func WrittenBefore() {
	s := "a"
	s = lib.Source()               // @source(before)
	defer func() { lib.Sink(s) }() // @sink(before)
}

// The value is gone before the statement: the call never sees it.
func OverwrittenBefore() {
	s := lib.Source()
	_ = s
	s = "a"
	defer func() { lib.Sink(s) }() // @sink(none)
}

// The arguments of a deferred call are evaluated at the statement.
func Argument() {
	s := "a"
	defer lib.Sink(s) // @sink(none)
	s = lib.Source()
	_ = s
}

// A call that is not deferred reads where it is.
func NotDeferred() {
	s := "a"
	f := func() { lib.Sink(s) } // @sink(none)
	f()
	s = lib.Source()
	_ = s
}

// The next two are known false findings: the value is always overwritten with a clean one before the call runs, with no
// return and no panic in between. A later write is never taken to run before the call, for where a panic may come between
// the two it does not. Here the value that the statement sees is kept.
func OverwrittenAfter() {
	s := lib.Source()              // @source(after)
	defer func() { lib.Sink(s) }() // @sink(after)
	s = "a"
}

// And here the value that is written after the statement.
func OverwrittenTwiceAfter() {
	s := "a"
	defer func() { lib.Sink(s) }() // @sink(twice)
	s = lib.Source()               // @source(twice)
	s = "b"
}
