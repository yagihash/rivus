// Package elempick calls a method with no body whose model says that the result is an element of either of two
// slices (pick.yaml): the element of each of them is handed out.
package elempick

import "example.com/cases/lib"

type T struct{ F, G string }

type Picker interface {
	Pick(a, b []*T) *T
}

func fromFirst(p Picker, a, b []*T) {
	lib.Sink(p.Pick(a, b).F) // @sink(first)
}

func fromSecond(p Picker, a, b []*T) {
	lib.Sink(p.Pick(a, b).F) // @sink(second)
}

func otherField(p Picker, a, b []*T) {
	lib.Sink(p.Pick(a, b).G)
}

func Run(p Picker) {
	fromFirst(p, []*T{{F: lib.Source()}}, []*T{{}})  // @source(first)
	fromSecond(p, []*T{{}}, []*T{{F: lib.Source()}}) // @source(second)
	otherField(p, []*T{{F: lib.Source()}}, []*T{{F: lib.Source()}})
}
