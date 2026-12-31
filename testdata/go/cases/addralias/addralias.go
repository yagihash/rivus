// Package addralias: a function puts the address of a field of one object into a field of another, and the caller writes through
// that field: the write is to the field whose address was taken, not to another object or another field. The address of an element
// of an array is not followed.
package addralias

import "example.com/cases/lib"

type Q struct{ n, m string }

type A struct{ p *string }

type W struct {
	in  Q
	ptr *Q
}

func set(a *A, q *Q) { a.p = &q.n }

func setTwice(a *A, q *Q) { set(a, q) }

func (a *A) take(q *Q) { a.p = &q.n }

func setNested(a *A, w *W) { a.p = &w.in.n }

func setThrough(a *A, w *W) { a.p = &w.ptr.n }

func SameFunc() {
	q, a := &Q{}, &A{}
	a.p = &q.n
	*a.p = lib.Source() // @source(same)
	lib.Sink(q.n)       // @sink(same)
}

func Across() {
	q, a := &Q{}, &A{}
	set(a, q)
	*a.p = lib.Source() // @source(across)
	lib.Sink(q.n)       // @sink(across)
}

func Twice() {
	q, a := &Q{}, &A{}
	setTwice(a, q)
	*a.p = lib.Source() // @source(twice)
	lib.Sink(q.n)       // @sink(twice)
}

func Method() {
	q, a := &Q{}, &A{}
	a.take(q)
	*a.p = lib.Source() // @source(method)
	lib.Sink(q.n)       // @sink(method)
}

func Nested() {
	w, a := &W{}, &A{}
	setNested(a, w)
	*a.p = lib.Source() // @source(nested)
	lib.Sink(w.in.n)    // @sink(nested)
}

func Through() {
	w, a := &W{ptr: &Q{}}, &A{}
	setThrough(a, w)
	*a.p = lib.Source() // @source(through)
	lib.Sink(w.ptr.n)   // @sink(through)
}

// no flow: another object, and another field of the same one
func Others() {
	q, q2, a := &Q{}, &Q{}, &A{}
	set(a, q)
	*a.p = lib.Source()
	lib.Sink(q2.n)
	lib.Sink(q.m)
}

// no flow: what is written through the field is not from outside
func Constant() {
	q, a := &Q{}, &A{}
	set(a, q)
	*a.p = "k"
	lib.Sink(q.n)
}
