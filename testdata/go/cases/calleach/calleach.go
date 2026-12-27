// Package calleach: a model's row of calls that hands an element of a container to a function (`with: ["arg0[]"]`) reads and
// writes the fields of an element that is a reference as a loop of the program over the same container does. Each shape is
// written twice: through lib.EachOf and as a loop.
package calleach

import "example.com/cases/lib"

type T struct{ F, G string }

func PtrModelRead() {
	s := []*T{{F: lib.Source()}} // @source(ptr-model-read)
	lib.EachOf(s, func(v *T) {
		lib.Sink(v.F) // @sink(ptr-model-read)
	})
}

func PtrModelReadOther() {
	s := []*T{{F: lib.Source()}}
	lib.EachOf(s, func(v *T) {
		lib.Sink(v.G) // @sink(none)
	})
}

func PtrModelWrite() {
	s := []*T{{F: ""}}
	lib.EachOf(s, func(v *T) {
		v.F = lib.Source() // @source(ptr-model-write)
	})
	lib.Sink(s[0].F) // @sink(ptr-model-write)
}

func PtrModelWriteOther() {
	s := []*T{{F: ""}}
	lib.EachOf(s, func(v *T) {
		v.F = lib.Source()
	})
	lib.Sink(s[0].G) // @sink(none)
}

func PtrLoopRead() {
	s := []*T{{F: lib.Source()}} // @source(ptr-loop-read)
	for _, v := range s {
		lib.Sink(v.F) // @sink(ptr-loop-read)
	}
}

func PtrLoopReadOther() {
	s := []*T{{F: lib.Source()}}
	for _, v := range s {
		lib.Sink(v.G) // @sink(none)
	}
}

func PtrLoopWrite() {
	s := []*T{{F: ""}}
	for _, v := range s {
		v.F = lib.Source() // @source(ptr-loop-write)
	}
	lib.Sink(s[0].F) // @sink(ptr-loop-write)
}

func PtrLoopWriteOther() {
	s := []*T{{F: ""}}
	for _, v := range s {
		v.F = lib.Source()
	}
	lib.Sink(s[0].G) // @sink(none)
}

func NestedModelRead() {
	s := [][]T{{{F: lib.Source()}}} // @source(nested-model-read)
	lib.EachOf(s, func(v []T) {
		lib.Sink(v[0].F) // @sink(nested-model-read)
	})
}

func NestedModelReadOther() {
	s := [][]T{{{F: lib.Source()}}}
	lib.EachOf(s, func(v []T) {
		lib.Sink(v[0].G) // @sink(none)
	})
}

func NestedModelWrite() {
	s := [][]T{{{F: ""}}}
	lib.EachOf(s, func(v []T) {
		v[0].F = lib.Source() // @source(nested-model-write)
	})
	lib.Sink(s[0][0].F) // @sink(nested-model-write)
}

func NestedModelWriteOther() {
	s := [][]T{{{F: ""}}}
	lib.EachOf(s, func(v []T) {
		v[0].F = lib.Source()
	})
	lib.Sink(s[0][0].G) // @sink(none)
}

func NestedLoopRead() {
	s := [][]T{{{F: lib.Source()}}} // @source(nested-loop-read)
	for _, v := range s {
		lib.Sink(v[0].F) // @sink(nested-loop-read)
	}
}

func NestedLoopReadOther() {
	s := [][]T{{{F: lib.Source()}}}
	for _, v := range s {
		lib.Sink(v[0].G) // @sink(none)
	}
}

func NestedLoopWrite() {
	s := [][]T{{{F: ""}}}
	for _, v := range s {
		v[0].F = lib.Source() // @source(nested-loop-write)
	}
	lib.Sink(s[0][0].F) // @sink(nested-loop-write)
}

func NestedLoopWriteOther() {
	s := [][]T{{{F: ""}}}
	for _, v := range s {
		v[0].F = lib.Source()
	}
	lib.Sink(s[0][0].G) // @sink(none)
}

func ValueModelRead() {
	s := []T{{F: lib.Source()}} // @source(value-model-read)
	lib.EachOf(s, func(v T) {
		lib.Sink(v.F) // @sink(value-model-read)
	})
}

func ValueModelReadOther() {
	s := []T{{F: lib.Source()}}
	lib.EachOf(s, func(v T) {
		lib.Sink(v.G) // @sink(none)
	})
}

func ValueModelWrite() {
	s := []T{{F: ""}}
	lib.EachOf(s, func(v T) {
		v.F = lib.Source()
	})
	lib.Sink(s[0].F) // @sink(none)
}

func ValueModelWriteOther() {
	s := []T{{F: ""}}
	lib.EachOf(s, func(v T) {
		v.F = lib.Source()
	})
	lib.Sink(s[0].G) // @sink(none)
}

func ValueLoopRead() {
	s := []T{{F: lib.Source()}} // @source(value-loop-read)
	for _, v := range s {
		lib.Sink(v.F) // @sink(value-loop-read)
	}
}

func ValueLoopReadOther() {
	s := []T{{F: lib.Source()}}
	for _, v := range s {
		lib.Sink(v.G) // @sink(none)
	}
}

func ValueLoopWrite() {
	s := []T{{F: ""}}
	for _, v := range s {
		v.F = lib.Source()
	}
	lib.Sink(s[0].F) // @sink(none)
}

func ValueLoopWriteOther() {
	s := []T{{F: ""}}
	for _, v := range s {
		v.F = lib.Source()
	}
	lib.Sink(s[0].G) // @sink(none)
}
