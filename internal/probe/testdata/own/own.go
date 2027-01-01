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
