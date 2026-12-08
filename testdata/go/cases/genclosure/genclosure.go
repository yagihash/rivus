// Package genclosure: a function literal made in a generic function is one function in the source, but go/ssa has it twice (in the
// body of the generic function and in its instance). A call of the value through a parameter has one candidate, not two
// (internal/valuecalls: sameLiteral): the flow has no dynamic_dispatch uncertainty. A function whose name ends in N has none, one
// that ends in U has it (the literal made at two places is two candidates).
package genclosure

import "example.com/cases/lib"

func applyG(f func(string) string, s string) string { return f(s) }
func applyP(f func(string) string, s string) string { return f(s) }
func applyC(f func(string) string, s string) string { return f(s) }

func GenericN[T ~string](p T) {
	s := string(p)
	f := func(n string) string { return n }
	lib.SinkAny(applyG(f, s))
}

func UseGenericN() { GenericN(lib.Source()) }

func PlainN() {
	f := func(n string) string { return n }
	lib.SinkAny(applyP(f, lib.Source()))
}

// two different literals, chosen at run time
func ChooseU(c bool) {
	f := func(n string) string { return n }
	if c {
		f = func(n string) string { return n + "" }
	}
	lib.SinkAny(applyC(f, lib.Source()))
}
