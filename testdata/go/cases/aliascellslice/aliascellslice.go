// Package aliascellslice: a model whose alias flow is from `arg0[]` is read as the cell of the values of a map (aliasCellLocs); given a
// slice, which is no map, the result still is the same storage as the cells of the argument, so a write through it is seen by a read of
// the slice.
package aliascellslice

import "example.com/cases/lib"

func WriteThroughView() {
	s := make([]string, 2)
	v := lib.CellView(s)
	v[0] = lib.Source() // @source(view)
	lib.Sink(s[0])      // @sink(view)
}

// A write to the slice is seen through the view.
func ReadThroughView() {
	s := make([]string, 2)
	v := lib.CellView(s)
	s[1] = lib.Source() // @source(read)
	lib.Sink(v[1])      // @sink(read)
}

// No alias, no flow.
func Unrelated() {
	s := make([]string, 2)
	_ = lib.CellView(s)
	t := make([]string, 2)
	t[0] = lib.Source()
	lib.Sink(s[0]) // @sink(none)
}
