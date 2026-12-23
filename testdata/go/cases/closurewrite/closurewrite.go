// Package closurewrite holds closures that write a field of an object and are passed to a function that calls them.
// The sink of each case but the controls reads what the closure wrote.
package closurewrite

import "example.com/cases/lib"

type T struct{ s, other string }

func each(a string, f func(string)) { f(a) }

func keep(f func(string)) {}

func (t *T) goParam(a string) { each(a, func(x string) { t.s = x }) }
func (t *T) hold()            { keep(func(x string) { t.s = x }) }

func Param() {
	t := &T{}
	t.goParam(lib.Source()) // @source(param)
	lib.Sink(t.s)           // @sink(param)
}

// control: a constant to another object
func OtherObject() {
	a, c := &T{}, &T{}
	a.goParam(lib.Source())
	c.goParam("const")
	lib.Sink(c.s) // @sink(other-object)
}

// control: another field of the object
func OtherField() {
	t := &T{}
	t.goParam(lib.Source())
	lib.Sink(t.other) // @sink(other-field)
}

// control: the closure is never called
func NotCalled() {
	t := &T{}
	t.hold()
	_ = lib.Source()
	lib.Sink(t.s) // @sink(not-called)
}
