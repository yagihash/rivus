// Package heldlist: a list that a struct holds, filled through a struct that a function returned. The fields of the
// elements stay apart, as when the struct is made in place.
package heldlist

import "example.com/cases/lib"

type item struct{ name, qty string }

type db struct{ rows []item }

type repo struct{ d *db }

type view struct{ rows *[]item }

func newRepo(d *db) *repo { return &repo{d} }

func newView(rows *[]item) view { return view{rows} }

func InPlace() {
	d := &db{}
	s := &repo{d}
	s.d.rows = append(s.d.rows, item{name: lib.Source()}) // @source(place)
	lib.Sink(d.rows[0].name)                              // @sink(place)
	lib.Sink(d.rows[0].qty)                               // @sink(none)
}

func Returned() {
	d := &db{}
	s := newRepo(d)
	s.d.rows = append(s.d.rows, item{name: lib.Source()}) // @source(ret)
	lib.Sink(d.rows[0].name)                              // @sink(ret)
	lib.Sink(s.d.rows[0].name)                            // @sink(ret)
	lib.Sink(d.rows[0].qty)                               // @sink(none)
	lib.Sink(s.d.rows[0].qty)                             // @sink(none)
}

func BothFields() {
	d := &db{}
	s := newRepo(d)
	s.d.rows = append(s.d.rows, item{
		name: lib.Source(), // @source(both)
		qty:  lib.Source(), // @source(other)
	})
	lib.Sink(d.rows[0].name) // @sink(both)
	lib.Sink(d.rows[0].qty)  // @sink(other)
}

func PointerToSlice() {
	d := &[]item{}
	s := newView(d)
	*s.rows = append(*s.rows, item{name: lib.Source()}) // @source(ptr)
	lib.Sink((*d)[0].name)                              // @sink(ptr)
	lib.Sink((*d)[0].qty)                               // @sink(none)
}

func shift(d db) db {
	d.rows = d.rows[1:]
	return d
}

// A callee may move the elements: the one that was second is the first of what it returns.
func Moved() {
	d := db{[]item{{}, {name: lib.Source()}}} // @source(moved)
	s := shift(d)
	lib.Sink(s.rows[0].name) // @sink(moved)
	lib.Sink(s.rows[0].qty)  // @sink(none)
}

type box struct{ d db }

func wrap(d db) box { return box{d} }

// The index of an element is not told apart below a returned struct: the callee may have moved the elements. The fields
// are.
func Indexed() {
	d := db{[]item{{}, {name: lib.Source()}}} // @source(idx)
	s := wrap(d)
	lib.Sink(s.d.rows[1].name) // @sink(idx)
	lib.Sink(s.d.rows[0].name) // @sink(idx)
	lib.Sink(s.d.rows[1].qty)  // @sink(none)
}
