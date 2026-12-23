// Package nocallback calls libraries that call a function they are given, with and without a function. Where nil is
// given for certain there is nothing to call: no note, and nothing assumed. Each other function is named after what the
// function given is.
package nocallback

import (
	"example.com/cases/cases/nocallback/dep"
	"example.com/cases/lib"
)

// Nil gives nil.
func Nil() { dep.Send("m", nil) }

// ZeroVar gives a variable that holds the zero value.
func ZeroVar() {
	var f func(*dep.Scope)
	dep.Send("m", f)
}

// BothNil gives nil from both branches.
func BothNil(b bool) {
	var f dep.Option
	if b {
		f = nil
	}
	lib.Sink(dep.Map(lib.Source(), f))
}

// Converted gives nil of the named type.
func Converted() { lib.Sink(dep.Map(lib.Source(), dep.Option(nil))) }

// Boxed gives a nil function as an interface.
func Boxed() {
	var f dep.Option
	lib.Sink(dep.Any(lib.Source(), f))
}

// Given gives a closure: it is applied.
func Given() {
	m := lib.Source()
	dep.Send(m, func(*dep.Scope) { lib.Sink(m) })
}

// Param passes its parameter on, whatever it is given.
func Param(f dep.Option) { lib.Sink(dep.Map(lib.Source(), f)) }

// CallsParam gives Param nil: the note stays in Param, which does not know it.
func CallsParam() { Param(nil) }

// Branch gives nil or a function.
func Branch(b bool) {
	var f dep.Option
	if b {
		f = func(string) {}
	}
	lib.Sink(dep.Map(lib.Source(), f))
}

// Either gives nil or the parameter.
func Either(b bool, g dep.Option) {
	var f dep.Option
	if b {
		f = g
	}
	lib.Sink(dep.Map(lib.Source(), f))
}
