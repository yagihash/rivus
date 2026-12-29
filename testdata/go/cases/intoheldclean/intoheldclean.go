// Package intoheldclean has a function of the project that a sanitizer row with into_held names.
package intoheldclean

import "example.com/cases/lib"

type T struct{ A string }

// Store has a row that says it puts a checked value into what dst holds. Its body writes other as it is.
func Store(s string, dst **T, other *T) { other.A = s }

// The object that the variable held before is not the one the call writes, so it is not clean for having been held.
func HeldBefore() {
	o := &T{}
	x := o
	x = &T{}
	Store(lib.Source(), &x, o) // @source(held_before)
	lib.Sink(o.A)              // @sink(held_before)
}
