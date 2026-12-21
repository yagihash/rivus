package callbacksany

import (
	"strings"

	"example.com/cases/lib"
)

// A function given to a row of calls as any (converted to an interface at the call) is the function the row calls.

func Literal() {
	src := lib.Source() // @source(any_literal)
	lib.ApplyAny(src, func(s string) string {
		lib.Sink(s) // @sink(any_literal)
		return ""
	})
}

func Captured() {
	src := lib.Source() // @source(any_captured)
	out := lib.ApplyAny("constant", func(string) string { return src })
	lib.Sink(out) // @sink(any_captured)
}

func named(s string) string {
	lib.Sink(s) // @sink(any_named)
	return ""
}

func Named() {
	src := lib.Source() // @source(any_named)
	lib.ApplyAny(src, named)
}

func Local() {
	src := lib.Source() // @source(any_local)
	f := func(s string) string {
		lib.Sink(s) // @sink(any_local)
		return ""
	}
	lib.ApplyAny(src, f)
}

// The conversion is made before the call.
func Converted() {
	src := lib.Source() // @source(any_converted)
	var a any = func(s string) string {
		lib.Sink(s) // @sink(any_converted)
		return ""
	}
	lib.ApplyAny(src, a)
}

type runner interface{ run() }

type method func(string) string

func (method) run() {}

// Through a named interface with a method on the way to any.
func ThroughNamed() {
	src := lib.Source() // @source(any_through_named)
	var r runner = method(func(s string) string {
		lib.Sink(s) // @sink(any_through_named)
		return ""
	})
	lib.ApplyAny(src, r)
}

type empty interface{}

// Through a named empty interface, whose underlying type is that of any.
func ThroughEmpty() {
	src := lib.Source() // @source(any_through_empty)
	var e empty = func(s string) string {
		lib.Sink(s) // @sink(any_through_empty)
		return ""
	}
	lib.ApplyAny(src, e)
}

// What the function does not return does not come out of the call.
func NotReturned() {
	src := lib.Source() // @source(any_decoy)
	out := lib.ApplyAny(src, func(string) string { return "constant" })
	lib.Sink(out) // @sink(none)
}

// A function without a body (modelled) given as any is the call of that function.
func Bodyless() {
	src := lib.Source() // @source(any_bodyless)
	out := lib.ApplyAny(src, strings.ToUpper)
	lib.Sink(out) // @sink(any_bodyless)
}

// One of two functions, chosen before the call.
func OneOfTwo(c bool) {
	src := lib.Source() // @source(any_two)
	var a any = func(s string) string { return "constant" }
	if c {
		a = func(s string) string {
			lib.Sink(s) // @sink(any_two)
			return ""
		}
	}
	lib.ApplyAny(src, a)
}
