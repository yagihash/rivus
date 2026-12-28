// Package elemresult takes an element out of a slice that a caller filled, by the functions of slices whose model hands
// it out: a field of the element has what the caller put there, and no other field.
package elemresult

import (
	"slices"

	"example.com/cases/lib"
)

type T struct{ F, G string }

func maxField(s []*T) {
	lib.Sink(slices.MaxFunc(s, func(a, b *T) int { return 0 }).F) // @sink(max)
}

func minField(s []*T) {
	lib.Sink(slices.MinFunc(s, func(a, b *T) int { return 0 }).F) // @sink(min)
}

func otherField(s []*T) {
	lib.Sink(slices.MaxFunc(s, func(a, b *T) int { return 0 }).G)
}

// a write through the element that was taken out is read through the name that it was put in with: by aliasing
func writeMax() {
	x, y := &T{}, &T{}
	s := []*T{x, y}
	slices.MaxFunc(s, func(a, b *T) int { return 0 }).F = lib.Source() // @source(write)
	lib.Sink(x.F)                                                      // @sink(write)
}

func Run() {
	maxField([]*T{{F: lib.Source()}}) // @source(max)
	minField([]*T{{F: lib.Source()}}) // @source(min)
	otherField([]*T{{F: lib.Source()}})
	writeMax()
}
