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

// The conversion is made before the call, and to a named interface on the way.
func Converted() {
	src := lib.Source() // @source(any_converted)
	var a any = func(s string) string {
		lib.Sink(s) // @sink(any_converted)
		return ""
	}
	lib.ApplyAny(src, a)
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
