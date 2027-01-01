// Package own has functions with shipped rows that call each other.
package own

import "example.com/own/other"

// Inner returns its first argument.
func Inner(a, b string) string { return a }

// Outer hands both on to Inner.
func Outer(a, b string) string { return Inner(a, b) }

// Across hands both on to a function of another package.
func Across(a, b string) string { return other.Pick(a, b) }

// Asm has no body in Go.
func Asm(s string) string

// ThroughAsm hands on to a function without a body.
func ThroughAsm(s string) string { return Asm(s) }

// Reg is filled after a pointer has been handed out.
type Reg struct{ p *string }

func (r *Reg) bind(p *string) { r.p = p }

// Var hands out a pointer that a later call writes through.
func (r *Reg) Var() *string {
	p := new(string)
	r.bind(p)
	return p
}

// Gen is generic: an instance of it is applied the row of its origin.
func Gen[T any](a, b T) T { return a }

// OuterGen hands both on to an instance of Gen.
func OuterGen(a, b string) string { return Gen(a, b) }

// Box has a method of a generic type.
type Box[T any] struct{ v T }

// Pick returns its first argument.
func (x *Box[T]) Pick(a, b T) T { return a }

// OuterBox hands both on to Pick of an instance of Box.
func OuterBox(a, b string) string {
	var x Box[string]
	return x.Pick(a, b)
}

// Doer is an interface with a row, which no body says.
type Doer interface{ Do(a, b string) string }

// Wrap has the method of Doer by embedding it.
type Wrap struct{ Doer }

// ThroughBound calls the row of Doer through a method value, which the compiler wraps.
func ThroughBound(w Wrap, a string) string {
	f := w.Do
	return f(a, "")
}
